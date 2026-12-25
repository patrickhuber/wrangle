package actions

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"

	"github.com/go-viper/mapstructure/v2"
	"github.com/patrickhuber/go-cross/filepath"
	"github.com/patrickhuber/go-cross/fs"
	"github.com/patrickhuber/go-log"
)

// Download defines the outer structure for a download task
type Download struct {
	Details *DownloadDetails `yaml:"download" mapstructure:"download"`
}

// DownloadDetails define the details for the download
type DownloadDetails struct {
	URL  string `yaml:"url"`
	Out  string `yaml:"out"`
	Hash string `yaml:"hash"`
}

type downloadProvider struct {
	name   string
	logger log.Logger
	fs     fs.FS
	path   filepath.Provider
}

// NewDownloadProvider creates a new download provider
func NewDownloadProvider(logger log.Logger, fs fs.FS, path filepath.Provider) Provider {
	return &downloadProvider{
		name:   "download",
		logger: logger,
		fs:     fs,
		path:   path,
	}
}

func (p *downloadProvider) Decode(object any) (*Action, error) {
	// map structure to Download
	var download = &Download{}
	err := mapstructure.Decode(object, download)
	if err != nil {
		return nil, err
	}
	// map Download to Task
	return &Action{
		Type: p.name,
		Parameters: map[string]any{
			"url":  download.Details.URL,
			"out":  download.Details.Out,
			"hash": download.Details.Hash,
		},
	}, nil
}

func (p *downloadProvider) Encode(tsk *Action) (*Download, error) {
	var download = &Download{}
	url, err := tsk.GetStringParameter("url")
	if err != nil {
		return nil, err
	}
	out, err := tsk.GetStringParameter("out")
	if err != nil {
		return nil, err
	}
	hash, _, err := tsk.GetOptionalStringParameter("hash")
	if err != nil {
		return nil, err
	}
	download.Details = &DownloadDetails{
		URL:  url,
		Out:  out,
		Hash: hash,
	}
	return download, nil
}

func (p *downloadProvider) Type() string {
	return p.name
}

func (p *downloadProvider) Execute(t *Action, ctx *Metadata) error {
	download, err := p.Encode(t)
	if err != nil {
		return err
	}
	return p.execute(download, ctx)
}

func (p *downloadProvider) execute(download *Download, ctx *Metadata) error {

	// ensure tool version path exists
	err := p.fs.MkdirAll(ctx.ToolVersionPath, 0775)
	if err != nil {
		return err
	}

	out := p.path.Join(ctx.ToolVersionPath, download.Details.Out)
	url := download.Details.URL

	p.logger.Debugf("downloading '%s' to '%s'", url, out)

	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer checkClose(resp.Body, &err)

	if resp.StatusCode >= 400 {
		return fmt.Errorf("error downloading '%s'. http status code: '%d'. http status: '%s'",
			url,
			resp.StatusCode,
			resp.Status)
	}

	directory := path.Dir(out)
	p.logger.Debugf("creating %s", directory)
	err = p.fs.MkdirAll(directory, 0775)
	if err != nil {
		return err
	}

	// create the file
	file, err := p.fs.Create(out)
	if err != nil {
		return err
	}

	defer checkClose(file, &err)

	// Write the body to file
	hasher := sha256.New()
	var written int64
	written, err = io.Copy(io.MultiWriter(file, hasher), resp.Body)
	if err != nil {
		return err
	}
	if written == 0 {
		return fmt.Errorf("zero bytes written to %s", out)
	}
	if expected := strings.TrimPrefix(strings.TrimSpace(download.Details.Hash), "sha256:"); expected != "" {
		actual := hex.EncodeToString(hasher.Sum(nil))
		if !strings.EqualFold(expected, actual) {
			if removeErr := p.fs.Remove(out); removeErr != nil {
				return fmt.Errorf("hash mismatch for %s: expected sha256:%s, got sha256:%s; remove invalid file: %w",
					out, expected, actual, removeErr)
			}
			return fmt.Errorf("hash mismatch for %s: expected sha256:%s, got sha256:%s", out, expected, actual)
		}
	}
	p.logger.Debugf("%d bytes written to %s", written, out)
	return err
}

// checkClose is used to check the return from Close in a defer
// statement.
func checkClose(c io.Closer, err *error) {
	cerr := c.Close()
	if *err == nil {
		*err = cerr
	}
}
