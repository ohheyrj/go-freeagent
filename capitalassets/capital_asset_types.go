package capitalassets

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/create"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// ListTypes returns the company's capital asset types with automatic pagination.
func ListTypes(ctx context.Context, c *freeagent.Client) ([]AssetType, error) {
	return freeagent.Paginate[AssetType](ctx, c, endpoint.CapitalAssetTypes, "capital_asset_types")
}

// GetType fetches an asset type by its internal numeric ID.
func GetType(ctx context.Context, c *freeagent.Client, capitalAssetTypeID string) (AssetType, error) {
	if err := validate.ID("capital asset type", capitalAssetTypeID); err != nil {
		return AssetType{}, err
	}

	path := endpoint.CapitalAssetTypes + "/" + capitalAssetTypeID

	result, err := response.Get[AssetType](ctx, c, path, "capital_asset_type")
	if err != nil {
		return AssetType{}, fmt.Errorf("get capital asset type: %w", err)
	}
	return result, nil
}

func typePayload(name string) (map[string]map[string]string, error) {
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("capital asset type name is required")
	}
	return map[string]map[string]string{"capital_asset_type": {"name": name}}, nil
}

// CreateType creates a custom asset type with a non-blank name. If FreeAgent
// returns only a Location header, the result contains just the URL.
func CreateType(ctx context.Context, c *freeagent.Client, name string) (AssetType, error) {
	payload, err := typePayload(name)
	if err != nil {
		return AssetType{}, err
	}
	return create.Post[AssetType](ctx, c, endpoint.CapitalAssetTypes, "capital_asset_type", payload)
}

// UpdateType renames an asset type by internal numeric ID and returns the updated type.
func UpdateType(ctx context.Context, c *freeagent.Client, capitalAssetTypeID, name string) (AssetType, error) {
	if err := validate.ID("capital asset type", capitalAssetTypeID); err != nil {
		return AssetType{}, err
	}
	payload, err := typePayload(name)
	if err != nil {
		return AssetType{}, err
	}
	path := endpoint.CapitalAssetTypes + "/" + capitalAssetTypeID
	_, body, err := c.DoRequest(ctx, http.MethodPut, path, payload)
	if err != nil {
		return AssetType{}, fmt.Errorf("update capital asset type: %w", err)
	}
	result, err := response.Decode[AssetType](body, "capital_asset_type")
	if err != nil {
		return AssetType{}, fmt.Errorf("decode updated capital asset type: %w", err)
	}
	return result, nil
}

// DeleteType removes a capital asset type by its internal numeric ID.
func DeleteType(ctx context.Context, c *freeagent.Client, capitalAssetTypeID string) error {
	return resource.Delete(ctx, c, "capital asset type", endpoint.CapitalAssetTypes, capitalAssetTypeID)
}
