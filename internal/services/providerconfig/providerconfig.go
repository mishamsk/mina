package providerconfig

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// Declaration names a provider and the one version of its document it knows.
type Declaration struct {
	ProviderID string
	Version    int
}

// Store keeps the configuration of the one provider it is bound to.
type Store interface {
	// Read returns the stored bytes; stored is false when there are none.
	Read() (data []byte, stored bool, err error)
	// Write replaces everything stored with data, or leaves it as it was.
	Write(data []byte) error
	// CheckWritable says why a write could not work now, and changes nothing stored.
	CheckWritable() error
}

// envelope is what a store holds: a provider's document and the version it was written in.
type envelope[T any] struct {
	Version  int `json:"version"`
	Document *T  `json:"document"`
}

// Load returns the provider's document, or found false when nothing is stored.
// An error means that the configuration is there but unreadable; its text says why and quotes nothing stored.
// Reading is strict: content that T does not declare is an error, so nothing stored is ever dropped in silence.
func Load[T any](store Store, declaration Declaration) (document T, found bool, err error) {
	data, stored, err := store.Read()
	if err != nil {
		return document, false, fmt.Errorf("provider configuration cannot be read: %w", err)
	}
	if !stored {
		return document, false, nil
	}
	var written struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(data, &written); err != nil {
		return document, false, errors.New("provider configuration is not a valid JSON document")
	}
	if written.Version != declaration.Version {
		return document, false, fmt.Errorf("provider configuration has a version this Mina does not know; it knows version %d", declaration.Version)
	}
	var content envelope[T]
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&content); err != nil || content.Document == nil {
		return document, false, fmt.Errorf("provider configuration does not hold a %s document", declaration.ProviderID)
	}

	return *content.Document, true, nil
}

// Save replaces the provider's whole stored document. An error's text says why and quotes nothing of the document.
func Save[T any](store Store, declaration Declaration, document T) error {
	data, err := json.MarshalIndent(envelope[T]{Version: declaration.Version, Document: &document}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode the %s document: %w", declaration.ProviderID, err)
	}

	return store.Write(append(data, '\n'))
}
