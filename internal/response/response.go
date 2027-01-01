// Package response decodes required fields from FreeAgent response envelopes.
package response

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

type requester interface {
	DoRequest(context.Context, string, string, any, ...map[string]string) (*http.Response, []byte, error)
}

// Get fetches a required resource or collection from a JSON envelope.
func Get[T any](ctx context.Context, c requester, endpoint, key string, headers ...map[string]string) (T, error) {
	return request[T](ctx, c, http.MethodGet, endpoint, key, nil, headers...)
}

// GetDefaultAdditionalText accepts an empty object for an unset invoice or estimate default.
func GetDefaultAdditionalText(ctx context.Context, c requester, endpoint string) (string, error) {
	resp, body, err := c.DoRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}
	var fields map[string]json.RawMessage
	if resp.StatusCode == http.StatusOK && json.Unmarshal(body, &fields) == nil && fields != nil && len(fields) == 0 {
		return "", nil
	}
	return Decode[string](body, "default_additional_text")
}

// GetPDF validates a resource ID and decodes the base64 content from its PDF endpoint.
func GetPDF(ctx context.Context, c requester, resource, endpoint, id string) ([]byte, error) {
	if err := validate.ID(resource, id); err != nil {
		return nil, err
	}
	type pdf struct {
		Content []byte `json:"content"`
	}
	result, err := Get[pdf](ctx, c, endpoint+"/"+id+"/pdf", "pdf")
	if err != nil {
		return nil, fmt.Errorf("get %s PDF: %w", resource, err)
	}
	if len(result.Content) == 0 {
		return nil, fmt.Errorf("no PDF content available for %s %s", resource, id)
	}
	return result.Content, nil
}

// Put sends a PUT request and decodes a required field from the JSON response.
// Pass nil for a bodyless request. Use Client.APIRequest for no-content responses.
func Put[T any](ctx context.Context, c requester, endpoint, key string, payload any, headers ...map[string]string) (T, error) {
	return request[T](ctx, c, http.MethodPut, endpoint, key, payload, headers...)
}

func request[T any](ctx context.Context, c requester, method, endpoint, key string, payload any, headers ...map[string]string) (T, error) {
	_, body, err := c.DoRequest(ctx, method, endpoint, payload, headers...)
	if err != nil {
		var zero T
		return zero, err
	}
	return Decode[T](body, key)
}

// Decode rejects missing and null fields but accepts explicit empty collections.
func Decode[T any](body []byte, key string) (T, error) {
	var zero T
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return zero, fmt.Errorf("decode %s response: %w", key, err)
	}
	raw := fields[key]
	if raw == nil || string(raw) == "null" {
		return zero, fmt.Errorf("missing or null %q in response", key)
	}
	var value T
	if err := json.Unmarshal(raw, &value); err != nil {
		return zero, fmt.Errorf("decode %s: %w", key, err)
	}
	return value, nil
}
