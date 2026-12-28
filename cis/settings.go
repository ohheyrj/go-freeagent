package cis

import (
	"context"
	"fmt"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
)

// GetSettings fetches the authenticated company's CIS settings.
func GetSettings(ctx context.Context, c *freeagent.Client) (Settings, error) {
	result, err := response.Get[Settings](ctx, c, endpoint.CISSettings, "cis_settings")
	if err != nil {
		return Settings{}, fmt.Errorf("fetch CIS settings: %w", err)
	}
	return result, nil
}

// UpdateSettings changes only the supplied CIS settings and returns the updated
// settings. FreeAgent applies either the whole update or none of it.
//
// Registering as a contractor generates CIS returns for each tax month from
// ReportingStartsOn. FreeAgent rejects changes to locked fields and
// deregistrations that the company's records do not allow.
func UpdateSettings(ctx context.Context, c *freeagent.Client, opts UpdateSettingsOptions) (Settings, error) {
	if err := validateUpdate(opts); err != nil {
		return Settings{}, err
	}
	payload := struct {
		Settings UpdateSettingsOptions `json:"cis_settings"`
	}{Settings: opts}
	result, err := response.Put[Settings](ctx, c, endpoint.CISSettings, "cis_settings", payload)
	if err != nil {
		return Settings{}, fmt.Errorf("update CIS settings: %w", err)
	}
	return result, nil
}
