package storage

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteNew(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "новий файл.json")
	if err := WriteNew(path, []byte("first")); err != nil {
		t.Fatal(err)
	}
	if err := WriteNew(path, []byte("replace")); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected existing file error: %v", err)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "first" {
		t.Fatalf("stored %q %v", b, err)
	}
	if err := WriteNew(filepath.Join(dir, "missing", "file"), nil); err == nil {
		t.Fatal("unexpected directory creation")
	}
	for _, name := range []string{dir, path, filepath.Join(dir, "missing")} {
		if _, err := Load(name); err == nil || !strings.Contains(err.Error(), filepath.Base(name)) {
			t.Errorf("expected path error, got %v", err)
		}
	}
}

type brokenWriter struct{ closed bool }

func (*brokenWriter) Write([]byte) (int, error) { return 0, nil }
func (w *brokenWriter) Close() error            { w.closed = true; return errors.New("close failure") }

func TestCleanup(t *testing.T) {
	w := &brokenWriter{}
	var removed string
	err := finish("new", w, []byte("abc"), func(path string) error {
		removed = path
		return errors.New("cleanup failure")
	})
	if !w.closed || removed != "new" || !errors.Is(err, io.ErrShortWrite) ||
		!strings.Contains(err.Error(), "close failure") || !strings.Contains(err.Error(), "cleanup failure") {
		t.Errorf("lost failure or cleanup: %v", err)
	}
}
