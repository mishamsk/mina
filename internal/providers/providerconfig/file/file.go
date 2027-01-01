package file

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/mishamsk/mina/internal/services/providerconfig"
)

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
