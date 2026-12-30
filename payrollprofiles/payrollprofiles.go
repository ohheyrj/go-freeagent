package payrollprofiles

import (
	"context"
	"fmt"
	"net/url"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns all pages of payroll profiles for the tax year ending in opts.Year.
// Set opts.UserID to restrict the results to one user.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) ([]Profile, error) {
	if err := validate.Year(opts.Year); err != nil {
		return nil, err
	}

	path := fmt.Sprintf(endpoint.PayrollProfiles+"/%d", opts.Year)

	if opts.UserID != "" {
		if err := validate.ID("user", opts.UserID); err != nil {
			return nil, err
		}

		query := url.Values{}
		query.Set("user", c.ResourceURL(endpoint.Users+"/"+opts.UserID))
		path += "?" + query.Encode()
	}

	return freeagent.Paginate[Profile](ctx, c, path, "profiles")
}
