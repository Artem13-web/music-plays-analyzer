// Package storage handles filesystem errors and never replaces an existing file.
package storage

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Artem13-web/music-plays-analyzer/analyzer/dataset"
)

func Load(path string) (dataset.Dataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return dataset.Dataset{}, err
	}
	d, readErr := dataset.Decode(f)
	if err := errors.Join(readErr, f.Close()); err != nil {
		return dataset.Dataset{}, fmt.Errorf("читання %q: %w", path, err)
	}
	return d, nil
}

func SamePath(a, b string) (bool, error) {
	x, err := filepath.Abs(a)
	if err != nil {
		return false, err
	}
	y, err := filepath.Abs(b)
	if err != nil {
		return false, err
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(x, y), nil
	}
	return x == y, nil
}

func WriteNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%q уже існує, виберіть нове ім’я: %w", path, err)
	}
	if err != nil {
		return err
	}
	return finish(path, f, data, os.Remove)
}

func finish(path string, f io.WriteCloser, data []byte, remove func(string) error) error {
	n, writeErr := f.Write(data)
	if n != len(data) && writeErr == nil {
		writeErr = io.ErrShortWrite
	}
	err := errors.Join(writeErr, f.Close())
	if err == nil {
		return nil
	}
	if cleanup := remove(path); cleanup != nil {
		err = errors.Join(err, fmt.Errorf("не вдалося прибрати неповний файл: %w", cleanup))
	}
	return fmt.Errorf("запис %q: %w", path, err)
}
