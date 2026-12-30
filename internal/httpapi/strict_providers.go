package httpapi

import (
	"context"

	"github.com/mishamsk/mina/internal/httpapi/openapi"
	"github.com/mishamsk/mina/internal/services/bankfeeds"
)

func (s *strictServer) GetProvider(_ context.Context, request openapi.GetProviderRequestObject) (openapi.GetProviderResponseObject, error) {
	return openapi.GetProvider200JSONResponse(providerResponse(request.ProviderId, s.deps.BankFeeds.Get())), nil
}

func (s *strictServer) RefreshProvider(ctx context.Context, request openapi.RefreshProviderRequestObject) (openapi.RefreshProviderResponseObject, error) {
	view, err := s.deps.BankFeeds.Refresh(ctx)
	if err != nil {
		return nil, err
	}
	return openapi.RefreshProvider200JSONResponse(providerResponse(request.ProviderId, view)), nil
}

func providerResponse(providerID openapi.ProviderId, view bankfeeds.View) openapi.ProviderResponse {
	response := openapi.ProviderResponse{
		ProviderId:  providerID,
		State:       openapi.ProviderState(view.State),
		Reason:      nullableText(view.Reason),
		Keys:        make([]openapi.ProviderKey, 0, len(view.Keys)),
		Settings:    settingFieldsResponse(view.Settings),
		Connections: make([]openapi.ProviderConnection, 0, len(view.Connections)),
	}
	for _, key := range view.Keys {
		response.Keys = append(response.Keys, openapi.ProviderKey{Name: key.Name, IsSet: key.IsSet})
	}
	for _, connection := range view.Connections {
		response.Connections = append(response.Connections, providerConnectionResponse(connection))
	}

	return response
}

func providerConnectionResponse(connection bankfeeds.Connection) openapi.ProviderConnection {
	response := openapi.ProviderConnection{
		Handle:           connection.Handle,
		BankName:         connection.BankName,
		Health:           openapi.ProviderConnectionHealth(connection.Health),
		ConsentExpiresAt: nullableOpenAPITimestamp(connection.ConsentExpiresAt),
		ConsentExpiring:  connection.ConsentExpiring,
		BankAccounts:     make([]openapi.ProviderBankAccount, 0, len(connection.BankAccounts)),
	}
	if connection.RepairReason != "" {
		reason := openapi.ProviderConnectionRepairReason(connection.RepairReason)
		response.RepairReason = &reason
	}
	if connection.LastError != nil {
		response.LastError = &openapi.ProviderConnectionError{
			Kind: openapi.ProviderConnectionErrorKind(connection.LastError.Kind), OccurredAt: connection.LastError.OccurredAt.UTC(),
		}
	}
	for _, account := range connection.BankAccounts {
		response.BankAccounts = append(response.BankAccounts, providerBankAccountResponse(account))
	}

	return response
}

func providerBankAccountResponse(account bankfeeds.BankAccount) openapi.ProviderBankAccount {
	response := openapi.ProviderBankAccount{
		Name:       account.Name,
		LastDigits: nullableText(account.LastDigits),
		Type:       account.Type,
		Subtype:    nullableText(account.Subtype),
		Mapping: openapi.ProviderBankAccountMapping{
			State:     openapi.ProviderBankAccountMappingState(account.Mapping.State),
			AccountId: account.Mapping.AccountID,
			FirstDay:  nullableOpenAPIDate(account.Mapping.FirstDay),
		},
	}
	if account.Balance != nil {
		response.Balance = &openapi.ProviderBankAccountBalance{
			Amount: account.Balance.Amount.String(), Currency: account.Balance.Currency, ReadAt: account.Balance.ReadAt.UTC(),
		}
	}

	return response
}

func nullableText(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
