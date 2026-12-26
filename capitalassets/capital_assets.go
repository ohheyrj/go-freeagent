package capitalassets

import (
	"context"
	"fmt"
	"net/url"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns capital assets with automatic pagination. Pass ListOptions{}
// for all assets without history.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) ([]Asset, error) {
	query := url.Values{}
	if opts.IncludeHistory {
		query.Set("include_history", "true")
	}

	switch opts.View {
	case "", "all":
		// Use FreeAgent's default view.
	case "disposed", "disposable":
		query.Set("view", opts.View)
	default:
		return nil, fmt.Errorf("invalid capital asset view %q", opts.View)
	}

	path := endpoint.CapitalAssets
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	return freeagent.Paginate[Asset](ctx, c, path, "capital_assets")
}

// Get fetches a capital asset by internal numeric ID. Set IncludeHistory to
// include events such as purchases, depreciation and disposal.
func Get(ctx context.Context, c *freeagent.Client, capitalAssetID string, opts GetOptions) (Asset, error) {
	if err := validate.ID("capital asset", capitalAssetID); err != nil {
		return Asset{}, err
	}

	path := endpoint.CapitalAssets + "/" + capitalAssetID

	if opts.IncludeHistory {
		path += "?include_history=true"
	}

	result, err := response.Get[Asset](ctx, c, path, "capital_asset")
	if err != nil {
		return Asset{}, fmt.Errorf("get capital asset: %w", err)
	}
	return result, nil
}
