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
func GetDefaultAdditionalText(ctx context.Context, c *freeagent.Client) (string, error) {
	result, err := response.Get[string](ctx, c, defaultAdditionalText, "default_additional_text")
	if err != nil {
		return "", fmt.Errorf("get default additional text: %w", err)
	}
	return result, nil
}

// UpdateDefaultAdditionalText changes the additional text shown on all of the
// company's estimates and returns the saved text.
func UpdateDefaultAdditionalText(ctx context.Context, c *freeagent.Client, text string) (string, error) {
	payload := struct {
		Text string `json:"default_additional_text"`
	}{Text: text}
	result, err := response.Put[string](ctx, c, defaultAdditionalText, "default_additional_text", payload)
	if err != nil {
		return "", fmt.Errorf("update default additional text: %w", err)
	}
	return result, nil
}

// DeleteDefaultAdditionalText removes the company's default additional estimate text.
func DeleteDefaultAdditionalText(ctx context.Context, c *freeagent.Client) error {
	if err := c.APIRequest(ctx, http.MethodDelete, defaultAdditionalText, nil, nil); err != nil {
		return fmt.Errorf("delete default additional text: %w", err)
	}
	return nil
}
