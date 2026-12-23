package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Storage abstracts binary object persistence so Beta local disk storage
// can be swapped for S3-compatible object storage in Production.
type Storage interface {
	Put(ctx context.Context, key string, r io.Reader) (string, error)
	Delete(ctx context.Context, key string) error
	PublicURL(key string) string
}

// LocalStorage stores uploaded files under a local directory.
type LocalStorage struct {
	baseDir       string
	publicBaseURL string
}

// NewLocal creates a LocalStorage rooted at baseDir.
func NewLocal(baseDir, publicBaseURL string) (*LocalStorage, error) {
	absDir, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, fmt.Errorf("resolve storage dir: %w", err)
	}
	if err := os.MkdirAll(absDir, 0o750); err != nil {
		return nil, fmt.Errorf("create storage dir: %w", err)
	}
	return &LocalStorage{
		baseDir:       absDir,
		publicBaseURL: strings.TrimRight(publicBaseURL, "/"),
	}, nil
}

func (s *LocalStorage) safePath(key string) (string, error) {
	clean := filepath.Clean(strings.TrimLeft(key, "/"))
	if clean == "." || strings.HasPrefix(clean, "..") {
		return "", fmt.Errorf("invalid storage key: %q", key)
	}
	full := filepath.Join(s.baseDir, clean)
	if !strings.HasPrefix(full, s.baseDir+string(os.PathSeparator)) {
		return "", fmt.Errorf("storage key escapes base directory: %q", key)
	}
	return full, nil
}

// Put writes the contents of r to key and returns its public URL.
func (s *LocalStorage) Put(_ context.Context, key string, r io.Reader) (string, error) {
	full, err := s.safePath(key)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		return "", fmt.Errorf("create parent dir: %w", err)
	}
	f, err := os.Create(full)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}
	defer func() { _ = f.Close() }()

	if _, err := io.Copy(f, r); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}
	return s.PublicURL(key), nil
}

// Delete removes the object at key if it exists.
func (s *LocalStorage) Delete(_ context.Context, key string) error {
	full, err := s.safePath(key)
	if err != nil {
		return err
	}
	if err := os.Remove(full); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete file: %w", err)
	}
	return nil
}

// PublicURL returns the public URL for key.
func (s *LocalStorage) PublicURL(key string) string {
	clean := strings.TrimLeft(filepath.ToSlash(filepath.Clean(key)), "/")
	return s.publicBaseURL + "/" + clean
}
