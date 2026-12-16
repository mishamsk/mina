// Package initialization owns household readiness and one-time setup.
package initialization

import "github.com/mishamsk/mina/internal/services"

// Initialized reports whether the household has everything required for use.
// There are no mandatory setup fields.
func Initialized() bool {
	return true
}

// Initialize rejects repeat setup without changing household data.
func Initialize() error {
	if Initialized() {
		return services.Conflict("household is already initialized")
	}
	return nil
}
