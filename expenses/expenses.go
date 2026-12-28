package expenses

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/create"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns expenses matching opts with automatic pagination.
// Pass ListOptions{} to use FreeAgent's default view with no
// additional filters.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) ([]Expense, error) {
	query := url.Values{}
	switch opts.View {
	case "":
		// Use FreeAgent's default view.
	case "recent", "recurring":
		query.Set("view", opts.View)
	default:
		return nil, fmt.Errorf("invalid view %q (must be recent or recurring)", opts.View)
	}

	if opts.ProjectID != "" {
		if err := validate.ID("project", opts.ProjectID); err != nil {
			return nil, err
		}
		query.Set("project", c.ResourceURL(endpoint.Projects+"/"+opts.ProjectID))
	}
	if opts.FromDate != "" {
		query.Set("from_date", opts.FromDate)
	}
	if opts.ToDate != "" {
		query.Set("to_date", opts.ToDate)
	}
	if opts.UpdatedSince != "" {
		query.Set("updated_since", opts.UpdatedSince)
	}

	path := endpoint.Expenses
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	return freeagent.Paginate[Expense](ctx, c, path, "expenses")
}

// Get fetches a single expense by its internal numeric ID,
// not its resource URL.
func Get(ctx context.Context, c *freeagent.Client, expenseID string) (Expense, error) {
	if err := validate.ID("expense", expenseID); err != nil {
		return Expense{}, err
	}

	path := endpoint.Expenses + "/" + expenseID

	result, err := response.Get[Expense](ctx, c, path, "expense")
	if err != nil {
		return Expense{}, fmt.Errorf(
			"get expense: %w", err,
		)
	}
	return result, nil
}

// Create creates an expense and returns the created resource.
// It validates any attachment before sending the request.
// If the response body omits the expense URL, it uses the Location
// header when present.
// An empty response with a Location header returns only the resource URL.
func Create(ctx context.Context, c *freeagent.Client, opts CreateOptions) (Expense, error) {
	if err := validateExpenseAttachment(opts.Attachment, opts.FileURL); err != nil {
		return Expense{}, err
	}

	payload := struct {
		Expense CreateOptions `json:"expense"`
	}{Expense: opts}
	return create.Post[Expense](ctx, c, endpoint.Expenses, "expense", payload)
}

// Update changes only the supplied fields of an expense by internal numeric ID.
// It does not fetch the expense before or after the update.
func Update(ctx context.Context, c *freeagent.Client, expenseID string, opts UpdateOptions) error {
	if err := validate.ID("expense", expenseID); err != nil {
		return err
	}
	if err := validateUpdate(opts); err != nil {
		return err
	}
	payload := struct {
		Expense UpdateOptions `json:"expense"`
	}{Expense: opts}
	if err := c.APIRequest(ctx, http.MethodPut, endpoint.Expenses+"/"+expenseID, payload, nil); err != nil {
		return fmt.Errorf("update expense: %w", err)
	}
	return nil
}

// Delete removes an expense by its internal numeric ID.
func Delete(ctx context.Context, c *freeagent.Client, expenseID string) error {
	return resource.Delete(ctx, c, "expense", endpoint.Expenses, expenseID)
}

// GetMileageSettings returns the company's historical mileage rates
// and available engine type and size options.
func GetMileageSettings(ctx context.Context, c *freeagent.Client) (MileageSettings, error) {
	path := endpoint.Expenses + "/mileage_settings"

	result, err := response.Get[MileageSettings](ctx, c, path, "mileage_settings")
	if err != nil {
		return MileageSettings{}, fmt.Errorf("get mileage settings: %w", err)
	}
	return result, nil
}
