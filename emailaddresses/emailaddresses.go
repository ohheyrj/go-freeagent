package emailaddresses

import (
	"context"
	"fmt"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
)

// List returns verified sender addresses as supplied by FreeAgent, including
// any display names. An empty list means no verified senders were returned.
func List(ctx context.Context, c *freeagent.Client) ([]string, error) {
	result, err := response.Get[[]string](ctx, c, endpoint.EmailAddresses, "email_addresses")
	if err != nil {
		return nil, fmt.Errorf("fetch email addresses: %w", err)
	}
	return result, nil
}
