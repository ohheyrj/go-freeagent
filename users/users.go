package users

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/create"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns users visible to the authenticated account.
func List(ctx context.Context, c *freeagent.Client) ([]User, error) {
	return freeagent.Paginate[User](ctx, c, endpoint.Users, "users")
}

// FetchNames lists users and maps each user URL to the user’s first and last name.
func FetchNames(ctx context.Context, c *freeagent.Client) (map[string]string, error) {
	users, err := List(ctx, c)
	if err != nil {
		return nil, err
	}
	m := make(map[string]string, len(users))
	for _, u := range users {
		m[u.URL] = u.FirstName + " " + u.LastName
	}
	return m, nil
}

// GetCurrent fetches the authenticated user's profile.
func GetCurrent(ctx context.Context, c *freeagent.Client) (User, error) {
	path := endpoint.Users + "/me"
	result, err := response.Get[User](ctx, c, path, "user")
	if err != nil {
		return User{}, fmt.Errorf("fetch user: %w", err)
	}
	return result, nil
}

// CurrentID fetches the authenticated user's internal numeric ID.
// If you already have a user, use [User.ID] to avoid another request.
func CurrentID(ctx context.Context, c *freeagent.Client) (string, error) {
	user, err := GetCurrent(ctx, c)
	if err != nil {
		return "", err
	}
	return user.ID()
}

// Create returns the saved user, or just the user URL for a Location-only response.
func Create(ctx context.Context, c *freeagent.Client, opts CreateOptions) (User, error) {
	if err := validateCreate(opts); err != nil {
		return User{}, err
	}
	payload := map[string]CreateOptions{"user": opts}
	return create.Post[User](ctx, c, endpoint.Users, "user", payload)
}

// Update changes selected fields of a user by internal numeric ID.
func Update(ctx context.Context, c *freeagent.Client, userID string, opts UpdateOptions) error {
	if err := validate.ID("user", userID); err != nil {
		return err
	}
	return update(ctx, c, endpoint.Users+"/"+userID, opts)
}

// UpdateCurrent changes the authenticated user's profile without looking up their ID.
func UpdateCurrent(ctx context.Context, c *freeagent.Client, opts UpdateOptions) error {
	return update(ctx, c, endpoint.Users+"/me", opts)
}

func update(ctx context.Context, c *freeagent.Client, path string, opts UpdateOptions) error {
	if opts == (UpdateOptions{}) {
		return fmt.Errorf("at least one user field must be provided")
	}
	if err := validateFields(opts); err != nil {
		return err
	}
	payload := map[string]UpdateOptions{"user": opts}
	if err := c.APIRequest(ctx, http.MethodPut, path, payload, nil); err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	return nil
}

// Delete removes a user by internal numeric ID.
func Delete(ctx context.Context, c *freeagent.Client, userID string) error {
	return resource.Delete(ctx, c, "user", endpoint.Users, userID)
}

// Get fetches a user by its internal numeric ID, not its resource URL.
func Get(ctx context.Context, c *freeagent.Client, userID string) (User, error) {
	if err := validate.ID("user", userID); err != nil {
		return User{}, err
	}

	path := endpoint.Users + "/" + userID

	result, err := response.Get[User](ctx, c, path, "user")
	if err != nil {
		return User{}, fmt.Errorf("get user: %w", err)
	}
	return result, nil
}
