package plaid

import (
	"context"
	"slices"

	sdk "github.com/plaid/plaid-go/v52"

	"github.com/mishamsk/mina/internal/services"
)

// Disconnect removes the connection at Plaid first, so that a connection Plaid still holds never leaves Mina.
func (p *Provider) Disconnect(ctx context.Context, connectionHandle string) error {
	connections := p.connections()
	index := slices.IndexFunc(connections, func(stored connection) bool { return stored.Handle == connectionHandle })
	if index < 0 {
		return services.NotFound("connection not found")
	}
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	_, err := p.client.Item.Remove(ctx, &sdk.ItemRemoveRequest{AccessToken: connections[index].AccessToken})
	if answer := plaidAnswer(err); err != nil && !itemGone(answer) {
		return refused(answer)
	}
	if err := p.save(func(connections []connection) []connection {
		return slices.DeleteFunc(connections, func(stored connection) bool { return stored.Handle == connectionHandle })
	}); err != nil {
		return services.Internal("the connection is removed at Plaid, but provider configuration cannot be written: " + err.Error())
	}

	return nil
}
