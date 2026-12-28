package properties

import (
	"context"
	"fmt"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/create"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns all properties, fetching all pages automatically.
func List(ctx context.Context, c *freeagent.Client) ([]Property, error) {
	return freeagent.Paginate[Property](ctx, c, endpoint.Properties, "properties")
}

// Get fetches a property by its positive numeric ID, not its resource URL.
func Get(ctx context.Context, c *freeagent.Client, propertyID string) (Property, error) {
	if err := validate.ID("property", propertyID); err != nil {
		return Property{}, err
	}
	result, err := response.Get[Property](ctx, c, endpoint.Properties+"/"+propertyID, "property")
	if err != nil {
		return Property{}, fmt.Errorf("fetch property: %w", err)
	}
	return result, nil
}

// Create adds a property. If FreeAgent returns only a Location header, the
// result contains just the URL.
func Create(ctx context.Context, c *freeagent.Client, opts CreateOptions) (Property, error) {
	if err := validateCreate(opts); err != nil {
		return Property{}, err
	}
	payload := map[string]CreateOptions{"property": opts}
	return create.Post[Property](ctx, c, endpoint.Properties, "property", payload)
}

// Update changes only the supplied fields of a property identified by its
// internal numeric ID and returns the updated property.
func Update(ctx context.Context, c *freeagent.Client, propertyID string, opts UpdateOptions) (Property, error) {
	if err := validate.ID("property", propertyID); err != nil {
		return Property{}, err
	}
	if err := validateUpdate(opts); err != nil {
		return Property{}, err
	}
	payload := map[string]UpdateOptions{"property": opts}
	result, err := response.Put[Property](ctx, c, endpoint.Properties+"/"+propertyID, "property", payload)
	if err != nil {
		return Property{}, fmt.Errorf("update property: %w", err)
	}
	return result, nil
}

// Delete removes a property by its internal numeric ID.
func Delete(ctx context.Context, c *freeagent.Client, propertyID string) error {
	return resource.Delete(ctx, c, "property", endpoint.Properties, propertyID)
}
