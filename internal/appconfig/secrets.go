package appconfig

import (
	"fmt"
	"os"
)

// DatabaseEncryptionKeyEnvironment is the sole accepted source for the
// database encryption key. The key is deliberately outside Config and settings
// snapshots.
const DatabaseEncryptionKeyEnvironment = "MINA_DATABASE_ENCRYPTION_KEY"

// BLSRegistrationKeyEnvironment is the sole source of the optional BLS Public
// Data API registration key. The key is deliberately outside Config and
// settings snapshots.
const BLSRegistrationKeyEnvironment = "MINA_BLS_REGISTRATION_KEY"

// APIKeyEnvironment is the sole source used by remote Mina client modes.
const APIKeyEnvironment = "MINA_API_KEY"

// DatabaseEncryptionKeyFromEnvironment returns the process database encryption
// key without admitting it to the ordinary configuration system.
func DatabaseEncryptionKeyFromEnvironment() (string, error) {
	key, present := os.LookupEnv(DatabaseEncryptionKeyEnvironment)
	if present && key == "" {
		return "", fmt.Errorf("%s must not be empty", DatabaseEncryptionKeyEnvironment)
	}

	return key, nil
}

// APIKeyFromEnvironment returns the remote client credential without admitting
// it to Config or settings snapshots.
func APIKeyFromEnvironment() string {
	return os.Getenv(APIKeyEnvironment)
}

// BLSRegistrationKeyFromEnvironment returns the optional BLS registration key
// without admitting it to the ordinary configuration system.
func BLSRegistrationKeyFromEnvironment() string {
	return os.Getenv(BLSRegistrationKeyEnvironment)
}
