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
)

func ReadFile(fs fs.FS, file string) (Config, error) {
	f, err := fs.Open(file)
	if err != nil {
		return Config{}, err
	}
	defer f.Close()

	e, err := getEncoding(file)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{}
	err = Decode(e, &cfg, f)
	return cfg, err
}

func WriteFile(fs fs.FS, file string, cfg Config) error {
	return writeFile(fs, file, cfg, os.O_TRUNC|os.O_CREATE|os.O_WRONLY)
}

func writeFile(fs fs.FS, file string, cfg Config, flags int) error {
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

func WriteFileIfNotExists(fs fs.FS, file string, defaultFactory func() (Config, error)) error {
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
