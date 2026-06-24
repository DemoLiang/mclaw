package filestore

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type LocalStore struct {
	BaseDir string
}

func NewLocalStore(baseDir string) *LocalStore {
	return &LocalStore{BaseDir: baseDir}
}

func (s *LocalStore) Save(relativePath string, reader io.Reader) (string, error) {
	if strings.Contains(relativePath, "..") {
		return "", fmt.Errorf("invalid path")
	}
	fullPath := filepath.Join(s.BaseDir, relativePath)
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	f, err := os.Create(fullPath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	_, err = io.Copy(f, reader)
	return fullPath, err
}

func (s *LocalStore) Open(relativePath string) (io.ReadCloser, error) {
	if strings.Contains(relativePath, "..") {
		return nil, fmt.Errorf("invalid path")
	}
	fullPath := filepath.Join(s.BaseDir, relativePath)
	return os.Open(fullPath)
}
