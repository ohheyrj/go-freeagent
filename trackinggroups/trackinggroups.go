package trackinggroups

import (
	"context"
	"fmt"
	"net/url"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns all pages of tracking groups. By default, FreeAgent excludes
// hidden groups and hidden labels.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) ([]TrackingGroup, error) {
	path := endpoint.TrackingGroups
	query := url.Values{}
	switch opts.OrderBy {
	case "":
		// Use FreeAgent's default ordering.
	case "name", "status", "labels_count":
		query.Set("order_by", opts.OrderBy)
	default:
		return nil, fmt.Errorf("invalid tracking group order_by %q", opts.OrderBy)
	}
	if opts.IncludeHidden {
		query.Set("include_hidden", "true")
	}
	if opts.ReverseOrder {
		query.Set("reverse", "true")
	}
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	return freeagent.Paginate[TrackingGroup](ctx, c, path, "tracking_groups")
}

// Get retrieves a tracking group by numeric ID, even if the group is hidden.
// The result includes all labels, including hidden ones.
func Get(ctx context.Context, c *freeagent.Client, trackingGroupID string) (TrackingGroup, error) {
	if err := validate.ID("tracking group", trackingGroupID); err != nil {
		return TrackingGroup{}, err
	}
	path := endpoint.TrackingGroups + "/" + trackingGroupID
	result, err := response.Get[TrackingGroup](ctx, c, path, "tracking_group")
	if err != nil {
		return TrackingGroup{}, fmt.Errorf("fetch tracking group: %w", err)
	}
	return result, nil
}
