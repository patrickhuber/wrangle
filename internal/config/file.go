package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"path/filepath"
	"strings"

	"github.com/patrickhuber/go-cross/fs"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
)

func ReadFile(fs fs.FS, file string) (configv1.Config, error) {
	f, err := fs.Open(file)
	if err != nil {
		return configv1.Config{}, err
	}
	defer f.Close()

	e, err := getEncoding(file)
	if err != nil {
		return configv1.Config{}, err
	}

	cfg := configv1.Config{}
	err = Decode(e, &cfg, f)
	return cfg, err
}

func WriteFile(fs fs.FS, file string, cfg configv1.Config) error {
	return writeFile(fs, file, cfg, os.O_TRUNC|os.O_CREATE|os.O_WRONLY)
}

func writeFile(fs fs.FS, file string, cfg configv1.Config, flags int) error {
	e, err := getEncoding(file)
	if err != nil {
		return err
	}
	var data bytes.Buffer
	if err := Encode(e, &data, cfg); err != nil {
		return err
	}
	f, err := fs.OpenFile(file, flags, 0644)
	if err != nil {
		if flags&os.O_EXCL != 0 && errors.Is(err, os.ErrExist) {
			return nil
		}
		return err
	}
	_, writeErr := io.Copy(f, &data)
	return errors.Join(writeErr, f.Close())
}

func WriteFileIfNotExists(fs fs.FS, file string, defaultFactory func() (configv1.Config, error)) error {
	exists, err := fs.Exists(file)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	cfg, err := defaultFactory()
	if err != nil {
		return err
	}
	return writeFile(fs, file, cfg, os.O_CREATE|os.O_EXCL|os.O_WRONLY)
}

func getEncoding(file string) (Encoding, error) {
	var encoding Encoding
	switch strings.ToLower(filepath.Ext(file)) {
	case ".yml", ".yaml":
		encoding = Yaml
	case ".json":
		encoding = Json
	case ".toml":
		encoding = Toml
	default:
		return encoding, fmt.Errorf("unable to determine encoding for file '%s'", file)
	}
	return encoding, nil
}
