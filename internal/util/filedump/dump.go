package filedump

import (
	"bufio"
	"os"
	"path/filepath"
)

func WriteAll(path, body string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil && filepath.Dir(path) != "." {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	_, err = w.WriteString(body)
	if err != nil {
		f.Close()
		return err
	}
	// Flush the in-memory buffer to the file before closing; otherwise
	// short writes stay buffered and the file ends up empty or truncated.
	if err := w.Flush(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
