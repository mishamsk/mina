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

func (s *strictServer) StartProviderSignIn(ctx context.Context, _ openapi.StartProviderSignInRequestObject) (openapi.StartProviderSignInResponseObject, error) {
	started, err := s.deps.BankFeeds.StartSignIn(ctx)
	if err != nil {
		return nil, err
	}
	return openapi.StartProviderSignIn200JSONResponse{SignIn: providerSignInResponse(started.SignIn), Address: started.Address}, nil
}

func (s *strictServer) CheckProviderSignIn(ctx context.Context, request openapi.CheckProviderSignInRequestObject) (openapi.CheckProviderSignInResponseObject, error) {
	signIn, err := s.deps.BankFeeds.CheckSignIn(ctx, request.Body.Handle)
	if err != nil {
		return nil, err
	}
	return openapi.CheckProviderSignIn200JSONResponse(providerSignInResponse(signIn)), nil
}

func (s *strictServer) DecideProviderSignIn(ctx context.Context, request openapi.DecideProviderSignInRequestObject) (openapi.DecideProviderSignInResponseObject, error) {
	signIn, err := s.deps.BankFeeds.DecideSignIn(ctx, request.Body.Handle, request.Body.Accept)
	if err != nil {
		return nil, err
	}
	return openapi.DecideProviderSignIn200JSONResponse(providerSignInResponse(signIn)), nil
}

func (s *strictServer) DisconnectProvider(ctx context.Context, request openapi.DisconnectProviderRequestObject) (openapi.DisconnectProviderResponseObject, error) {
	view, err := s.deps.BankFeeds.Disconnect(ctx, request.Body.ConnectionHandle)
	if err != nil {
		return nil, err
	}
	return openapi.DisconnectProvider200JSONResponse(providerResponse(request.ProviderId, view)), nil
}

func providerResponse(providerID openapi.ProviderId, view bankfeeds.View) openapi.ProviderResponse {
	response := openapi.ProviderResponse{
		ProviderId:  providerID,
		State:       openapi.ProviderState(view.State),
		Reason:      nullableText(view.Reason),
		Keys:        make([]openapi.ProviderKey, 0, len(view.Keys)),
		Settings:    settingFieldsResponse(view.Settings),
		SignIns:     make([]openapi.ProviderSignIn, 0, len(view.SignIns)),
		Connections: make([]openapi.ProviderConnection, 0, len(view.Connections)),
	}
	for _, key := range view.Keys {
		response.Keys = append(response.Keys, openapi.ProviderKey{Name: key.Name, IsSet: key.IsSet})
	}
	for _, signIn := range view.SignIns {
		response.SignIns = append(response.SignIns, providerSignInResponse(signIn))
	}
	for _, connection := range view.Connections {
		response.Connections = append(response.Connections, providerConnectionResponse(connection))
	}

	return response
}

func providerSignInResponse(signIn bankfeeds.SignIn) openapi.ProviderSignIn {
	response := openapi.ProviderSignIn{
		Handle:           signIn.Handle,
		State:            openapi.ProviderSignInState(signIn.State),
		ExpiresAt:        signIn.ExpiresAt.UTC(),
		ConnectionHandle: nullableText(signIn.ConnectionHandle),
		Matches:          make([]openapi.ProviderSignInMatch, 0, len(signIn.Matches)),
	}
	for _, match := range signIn.Matches {
		response.Matches = append(response.Matches, openapi.ProviderSignInMatch{
			ConnectionHandle: match.ConnectionHandle, BankName: match.BankName,
			AccountName: match.AccountName, LastDigits: nullableText(match.LastDigits),
		})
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
