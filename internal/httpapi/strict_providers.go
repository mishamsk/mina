package httpapi

import (
	"context"

	"github.com/mishamsk/mina/internal/httpapi/openapi"
	"github.com/mishamsk/mina/internal/services/bankfeeds"
)

func (s *strictServer) GetProvider(ctx context.Context, request openapi.GetProviderRequestObject) (openapi.GetProviderResponseObject, error) {
	view, err := s.deps.BankFeeds.Get(ctx)
	if err != nil {
		return nil, err
	}
	return openapi.GetProvider200JSONResponse(providerResponse(request.ProviderId, view)), nil
}

func (s *strictServer) RefreshProvider(ctx context.Context, request openapi.RefreshProviderRequestObject) (openapi.RefreshProviderResponseObject, error) {
	view, err := s.deps.BankFeeds.Refresh(ctx)
	if err != nil {
		return nil, err
	}
	return openapi.RefreshProvider200JSONResponse(providerResponse(request.ProviderId, view)), nil
}

func (s *strictServer) StartProviderSignIn(ctx context.Context, request openapi.StartProviderSignInRequestObject) (openapi.StartProviderSignInResponseObject, error) {
	var repaired string
	if request.Body != nil && request.Body.ConnectionHandle != nil {
		repaired = *request.Body.ConnectionHandle
	}
	started, err := s.deps.BankFeeds.StartSignIn(ctx, repaired)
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

func (s *strictServer) SetProviderMapping(ctx context.Context, request openapi.SetProviderMappingRequestObject) (openapi.SetProviderMappingResponseObject, error) {
	input := bankfeeds.MappingInput{
		ConnectionHandle: request.Body.ConnectionHandle, BankAccountHandle: request.Body.BankAccountHandle,
		State: bankfeeds.MappingState(request.Body.State), AccountID: request.Body.AccountId, FirstDay: nullableCivilDateFromOpenAPI(request.Body.FirstDay),
	}
	result, err := s.deps.BankFeeds.SetMapping(ctx, input)
	if err != nil {
		return nil, err
	}
	response := openapi.SetProviderMapping200JSONResponse{BankAccount: providerBankAccountResponse(result.BankAccount)}
	if result.Unlinked != nil {
		response.Unlinked = &openapi.ProviderUnlinkedBankAccount{
			ConnectionHandle: result.Unlinked.ConnectionHandle, BankAccountHandle: result.Unlinked.BankAccountHandle,
			BankName: result.Unlinked.BankName, Name: result.Unlinked.Name,
		}
	}
	return response, nil
}

func (s *strictServer) GetProviderSuggestedFirstDay(ctx context.Context, request openapi.GetProviderSuggestedFirstDayRequestObject) (openapi.GetProviderSuggestedFirstDayResponseObject, error) {
	suggested, err := s.deps.BankFeeds.SuggestFirstDay(ctx, request.Params.AccountId)
	if err != nil {
		return nil, err
	}
	return openapi.GetProviderSuggestedFirstDay200JSONResponse{
		FirstDay: openAPIDate(suggested.FirstDay), Basis: openapi.ProviderFirstDayBasis(suggested.Basis),
	}, nil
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
	if connection.LastLoad != nil {
		response.LastLoad = &openapi.ProviderConnectionLastLoad{
			FinishedAt: connection.LastLoad.FinishedAt.UTC(), SkipReason: nullableSkipReason(connection.LastLoad.Skipped),
		}
	}
	if connection.Period != nil {
		response.Period = &openapi.ProviderConnectionPeriod{From: openAPIDate(connection.Period.From), Through: openAPIDate(connection.Period.Through)}
	}
	for _, account := range connection.BankAccounts {
		response.BankAccounts = append(response.BankAccounts, providerBankAccountResponse(account))
	}

	return response
}

func providerBankAccountResponse(account bankfeeds.BankAccount) openapi.ProviderBankAccount {
	response := openapi.ProviderBankAccount{
		Handle:     account.Handle,
		Name:       account.Name,
		LastDigits: nullableText(account.LastDigits),
		Type:       account.Type,
		Subtype:    nullableText(account.Subtype),
		Mapping:    openapi.ProviderBankAccountMapping{State: openapi.ProviderBankAccountMappingState(account.Mapping.State)},
	}
	if mapped := account.Mapping.Account; mapped != nil {
		response.Mapping.AccountId, response.Mapping.AccountName = &mapped.ID, &mapped.Name
		response.Mapping.FirstDay = nullableOpenAPIDate(&mapped.FirstDay)
		if mapped.Waiting != "" {
			reason := openapi.ProviderMappingWaitingReason(mapped.Waiting)
			response.Mapping.WaitingReason = &reason
		}
	}
	if account.Suggested != nil {
		response.SuggestedAccount = &openapi.ProviderSuggestedAccount{AccountId: account.Suggested.ID, AccountName: account.Suggested.Name}
	}
	if account.Balance != nil {
		response.Balance = &openapi.ProviderBankAccountBalance{
			Amount: account.Balance.Amount.String(), Currency: account.Balance.Currency, ReadAt: account.Balance.ReadAt.UTC(),
		}
	}
	if account.Comparison != nil {
		response.BalanceComparison = &openapi.ProviderBalanceComparison{State: openapi.ProviderBalanceComparisonState(account.Comparison.State)}
		if mina := account.Comparison.Mina; mina != nil {
			posted, withPending, difference := mina.Posted.String(), mina.WithPending.String(), mina.Difference.String()
			response.BalanceComparison.PostedBalance, response.BalanceComparison.BalanceWithPending = &posted, &withPending
			response.BalanceComparison.Difference = &difference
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
