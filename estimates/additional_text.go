package estimates

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
)

const defaultAdditionalText = endpoint.Estimates + "/default_additional_text"

// GetDefaultAdditionalText returns the additional text shown on all of the
// company's estimates.
// An unset or explicitly empty default returns "" and a nil error.
func GetDefaultAdditionalText(ctx context.Context, c *freeagent.Client) (string, error) {
	result, err := response.GetDefaultAdditionalText(ctx, c, defaultAdditionalText)
	if err != nil {
		return "", fmt.Errorf("get default additional text: %w", err)
	}
	return result, nil
}

// SetDefaultAdditionalText sets the additional text shown on all of the
// company's estimates.
func SetDefaultAdditionalText(ctx context.Context, c *freeagent.Client, text string) error {
	payload := map[string]string{"default_additional_text": text}
	if err := c.APIRequest(ctx, http.MethodPut, defaultAdditionalText, payload, nil); err != nil {
		return fmt.Errorf("set default additional text: %w", err)
	}
	return nil
}

// DeleteDefaultAdditionalText removes the company's default additional estimate text.
func DeleteDefaultAdditionalText(ctx context.Context, c *freeagent.Client) error {
	if err := c.APIRequest(ctx, http.MethodDelete, defaultAdditionalText, nil, nil); err != nil {
		return fmt.Errorf("delete default additional text: %w", err)
	}
	return nil
}
