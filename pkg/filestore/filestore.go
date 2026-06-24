package filestore

import "io"

type Store interface {
	Save(path string, reader io.Reader) (string, error)
	Open(path string) (io.ReadCloser, error)
}
