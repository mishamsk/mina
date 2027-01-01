// Command plaidrepair makes Plaid Sandbox ask for a new sign-in on the bank connection of a scratch Mina.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	sdk "github.com/plaid/plaid-go/v52"
	"github.com/plaid/plaid-go/v52/client"
	"github.com/plaid/plaid-go/v52/option"

	"github.com/mishamsk/mina/internal/appconfig"
)

const callTimeout = 30 * time.Second

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: plaidrepair <config directory>")
		os.Exit(2)
	}
	outcome, done := forceRepair(os.Args[1])
	fmt.Println(outcome)
	if !done {
		os.Exit(1)
	}
}

// forceRepair answers with one of its own sentences. An error is never shown, because it can hold a token or Plaid's raw answer.
func forceRepair(directory string) (outcome string, done bool) {
	stored, err := os.ReadFile(filepath.Join(directory, "provider-plaid.json"))
	if os.IsNotExist(err) {
		return "No bank is connected yet.", false
	}
	var document struct {
		Connections []struct {
			AccessToken string `json:"access_token"`
			Environment string `json:"environment"`
		} `json:"connections"`
	}
	if err != nil || json.Unmarshal(stored, &document) != nil {
		return "The stored connections could not be read.", false
	}

	for _, connection := range document.Connections {
		if connection.Environment != "sandbox" {
			continue
		}
		if err := resetLogin(connection.AccessToken); err != nil {
			return "Plaid Sandbox did not confirm it.", false
		}

		return "The connection now needs a new sign-in. Refresh it in Mina to see that.", true
	}

	return "No bank is connected yet.", false
}

// resetLogin passes the SDK every value that it would otherwise read from its own environment variables or default to Production.
func resetLogin(accessToken string) error {
	ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
	defer cancel()
	clientID, version := os.Getenv(appconfig.PlaidClientIDEnvironment), "2020-09-14"
	plaid := client.NewClient(
		option.WithBaseURL(sdk.Environments.Sandbox), option.WithVersion(&version),
		option.WithClientID(&clientID), option.WithSecret(os.Getenv(appconfig.PlaidSecretEnvironment)),
	)
	_, err := plaid.Sandbox.ResetItemLogin(ctx, &sdk.SandboxItemResetLoginRequest{AccessToken: accessToken})

	return err
}
