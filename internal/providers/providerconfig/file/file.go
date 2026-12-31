package file

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/mishamsk/mina/internal/services/providerconfig"
)

const directoryMode = 0o700

// Store keeps one provider's configuration in one file.
type Store struct {
	path string
}

var _ providerconfig.Store = (*Store)(nil)

// NewStore binds a store to the provider's file in the directory of the resolved config-file location.
// An empty location is a host that keeps no provider configuration.
func NewStore(configFilePath string, providerID string) *Store {
	if configFilePath == "" {
		return &Store{}
	}
	return &Store{path: filepath.Join(filepath.Dir(configFilePath), "provider-"+providerID+".json")}
}

// Read returns the file's bytes; stored is false when the file or its location does not exist.
func (s *Store) Read() (data []byte, stored bool, err error) {
	if s.path == "" {
		return nil, false, nil
	}
	data, err = os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	return data, true, nil
}

// Write replaces the file whole. Only its owner can read and write the result.
func (s *Store) Write(data []byte) error {
	temporary, err := s.createTemporary()
	if err != nil {
		return err
	}
	_, err = temporary.Write(data)
	if err == nil {
		err = temporary.Sync()
	}
	if closeErr := temporary.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(temporary.Name(), s.path)
	}
	if err != nil {
		_ = os.Remove(temporary.Name())
	}

	return err
}

// CheckWritable creates and removes the temporary file a write starts with.
func (s *Store) CheckWritable() error {
	temporary, err := s.createTemporary()
	if err != nil {
		return err
	}

	return errors.Join(temporary.Close(), os.Remove(temporary.Name()))
}

// createTemporary makes a file beside the stored one, creating the directory when the host has none yet.
func (s *Store) createTemporary() (*os.File, error) {
	if s.path == "" {
		return nil, errors.New("this Mina has no config-file location")
	}
	directory := filepath.Dir(s.path)
	if err := os.MkdirAll(directory, directoryMode); err != nil {
		return nil, err
	}

	return os.CreateTemp(directory, "."+filepath.Base(s.path)+".*")
}
