package httpapi

import (
	"context"

	"github.com/mishamsk/mina/internal/httpapi/openapi"
	"github.com/mishamsk/mina/internal/services/matchlinks"
)

func (s *strictServer) ListMatchLinks(ctx context.Context, request openapi.ListMatchLinksRequestObject) (openapi.ListMatchLinksResponseObject, error) {
	params := request.Params
	listed, err := s.deps.MatchLinks.List(ctx, matchlinks.ListOptions{
		State: (*matchlinks.State)(params.State), Kind: (*matchlinks.Kind)(params.Kind), AccountID: params.AccountId,
		Limit: params.Limit, Offset: offsetParam(params.Offset),
	})
	if err != nil {
		return nil, err
	}

	return openapi.ListMatchLinks200JSONResponse{MatchLinks: matchLinkResponses(listed.Items), TotalCount: listed.TotalCount}, nil
}

func (s *strictServer) CreateMatchLink(ctx context.Context, request openapi.CreateMatchLinkRequestObject) (openapi.CreateMatchLinkResponseObject, error) {
	link, err := s.deps.MatchLinks.Create(ctx, request.Body.RecordId, request.Body.OtherRecordId)
	if err != nil {
		return nil, err
	}

	return openapi.CreateMatchLink201JSONResponse(matchLinkResponse(link)), nil
}

func (s *strictServer) FindMatchLinks(ctx context.Context, _ openapi.FindMatchLinksRequestObject) (openapi.FindMatchLinksResponseObject, error) {
	proposed, err := s.deps.MatchLinks.Find(ctx)
	if err != nil {
		return nil, err
	}

	return openapi.FindMatchLinks200JSONResponse{Proposed: proposed}, nil
}

func (s *strictServer) ApproveMatchLinks(ctx context.Context, request openapi.ApproveMatchLinksRequestObject) (openapi.ApproveMatchLinksResponseObject, error) {
	approvals := make([]matchlinks.Approval, 0, len(request.Body.Approvals))
	for _, approval := range request.Body.Approvals {
		approvals = append(approvals, matchlinks.Approval{LinkID: approval.MatchLinkId, Revision: approval.Revision})
	}
	result, err := s.deps.MatchLinks.Approve(ctx, approvals)
	if err != nil {
		return nil, err
	}
	response := openapi.ApproveMatchLinks200JSONResponse{Merged: matchLinkResponses(result.Merged), Skipped: []openapi.SkippedMatchLink{}}
	for _, skipped := range result.Skipped {
		response.Skipped = append(response.Skipped, openapi.SkippedMatchLink{MatchLinkId: skipped.LinkID, Reason: openapi.MatchLinkSkipReason(skipped.Reason)})
	}

	return response, nil
}

func (s *strictServer) RejectMatchLink(ctx context.Context, request openapi.RejectMatchLinkRequestObject) (openapi.RejectMatchLinkResponseObject, error) {
	link, err := s.deps.MatchLinks.Reject(ctx, request.MatchLinkId)
	if err != nil {
		return nil, err
	}

	return openapi.RejectMatchLink200JSONResponse(matchLinkResponse(link)), nil
}

func (s *strictServer) SplitMatchLink(ctx context.Context, request openapi.SplitMatchLinkRequestObject) (openapi.SplitMatchLinkResponseObject, error) {
	link, err := s.deps.MatchLinks.Split(ctx, request.MatchLinkId)
	if err != nil {
		return nil, err
	}

	return openapi.SplitMatchLink200JSONResponse(matchLinkResponse(link)), nil
}

func matchLinkResponses(links []matchlinks.View) []openapi.MatchLink {
	responses := make([]openapi.MatchLink, 0, len(links))
	for _, link := range links {
		responses = append(responses, matchLinkResponse(link))
	}

	return responses
}

func matchLinkResponse(link matchlinks.View) openapi.MatchLink {
	response := openapi.MatchLink{
		MatchLinkId: link.ID, Kind: openapi.MatchLinkKind(link.Kind), State: openapi.MatchLinkState(link.State), Basis: openapi.MatchLinkBasis(link.Basis),
		IsExact: link.IsExact, RecordId: link.Record.RecordID, OtherRecordId: link.Other.RecordID,
		Transaction: transactionAPIResponse(link.Transaction), OtherTransaction: transactionAPIResponse(link.OtherTransaction),
		Discards: openapi.MatchLinkDiscards{
			AccountIds: append([]int64{}, link.Discards.AccountIDs...), CategoryIds: append([]int64{}, link.Discards.CategoryIDs...),
			TagIds: append([]int64{}, link.Discards.TagIDs...), MemberIds: append([]int64{}, link.Discards.MemberIDs...),
			Memos: append([]string{}, link.Discards.Memos...),
		},
		Revision: link.Revision, CreatedAt: link.CreatedAt, UpdatedAt: link.UpdatedAt,
	}
	if link.Absorbed != nil {
		response.AbsorbedRecordId = &link.Absorbed.RecordID
	}

	return response
}
