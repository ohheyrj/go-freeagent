package capitalassets

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestListTypes(t *testing.T) {
	const path = "/capital_asset_types?page=1&per_page=100"
	c := testutil.MockSingleGET(t, path, `{"capital_asset_types":[{"name":"Computer Equipment","system_default":true},{"name":"Tools","system_default":false}]}`)
	got, err := ListTypes(t.Context(), c)
	if err != nil || len(got) != 2 || !got[0].SystemDefault || got[1].SystemDefault || got[1].Name != "Tools" {
		t.Fatalf("types: %+v, %v", got, err)
	}
	testutil.CheckGETErrors(t, ListTypes, path, "capital_asset_types")
}

func TestGetType(t *testing.T) {
	c := testutil.MockSingleGET(t, "/capital_asset_types/42", `{"capital_asset_type":{"url":"/capital_asset_types/42","name":"Tools","created_at":"2024-01-01T00:00:00Z","updated_at":"2024-01-02T00:00:00Z"}}`)
	got, err := GetType(t.Context(), c, "42")
	want := AssetType{URL: "/capital_asset_types/42", Name: "Tools", CreatedAt: "2024-01-01T00:00:00Z", UpdatedAt: "2024-01-02T00:00:00Z"}
	if err != nil || got != want {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
	testutil.CheckGETByIDErrors(t, GetType, "/capital_asset_types", "capital_asset_type")
}

func TestTypeValidation(t *testing.T) {
	c := testutil.NoRequests(t)
	for _, name := range []string{"", " \t\n"} {
		if _, err := CreateType(t.Context(), c, name); err == nil {
			t.Errorf("create accepted %q", name)
		}
		if _, err := UpdateType(t.Context(), c, "42", name); err == nil {
			t.Errorf("update accepted %q", name)
		}
	}
	if _, err := UpdateType(t.Context(), c, "0", "Tools"); err == nil {
		t.Error("accepted zero ID")
	}
}

func mockTypeWrite(t *testing.T, method string, status int, body string, headers http.Header) *freeagent.Client {
	t.Helper()
	path := "/capital_asset_types"
	if method == http.MethodPut {
		path += "/42"
	}
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("made %d requests, want 1", calls)
		}
	})
	return &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != method || r.URL.String() != freeagent.DefaultBaseURL+path || r.Body == nil {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		var payload map[string]map[string]string
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		want := map[string]map[string]string{"capital_asset_type": {"name": "Tools"}}
		if !reflect.DeepEqual(payload, want) {
			t.Errorf("payload = %v, want %v", payload, want)
		}
		return &http.Response{StatusCode: status, Header: headers, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
}

const typeResponse = `{"capital_asset_type":{"url":"/capital_asset_types/42","name":"Tools"}}`

func TestCreateType(t *testing.T) {
	c := mockTypeWrite(t, http.MethodPost, http.StatusCreated, typeResponse, nil)
	got, err := CreateType(t.Context(), c, "Tools")
	if err != nil || got.Name != "Tools" || got.URL != "/capital_asset_types/42" {
		t.Errorf("created type: %+v, %v", got, err)
	}
	c = mockTypeWrite(t, http.MethodPost, http.StatusCreated, "", http.Header{"Location": {"/capital_asset_types/42"}})
	got, err = CreateType(t.Context(), c, "Tools")
	if err != nil || got != (AssetType{URL: "https://api.freeagent.com/capital_asset_types/42"}) {
		t.Errorf("Location fallback: %+v, %v", got, err)
	}
}

func TestUpdateType(t *testing.T) {
	c := mockTypeWrite(t, http.MethodPut, http.StatusOK, typeResponse, nil)
	got, err := UpdateType(t.Context(), c, "42", "Tools")
	if err != nil || got.Name != "Tools" || got.URL != "/capital_asset_types/42" {
		t.Errorf("updated type: %+v, %v", got, err)
	}
	for _, body := range []string{"", "{", "{}", `{"capital_asset_type":null}`} {
		c := mockTypeWrite(t, http.MethodPut, http.StatusOK, body, nil)
		if _, err := UpdateType(t.Context(), c, "42", "Tools"); err == nil {
			t.Errorf("accepted response %q", body)
		}
	}
}

func TestTypeWriteErrors(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut} {
		c := mockTypeWrite(t, method, http.StatusForbidden, "", nil)
		var err error
		if method == http.MethodPost {
			_, err = CreateType(t.Context(), c, "Tools")
		} else {
			_, err = UpdateType(t.Context(), c, "42", "Tools")
		}
		var apiErr *freeagent.APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden || apiErr.Method != method {
			t.Errorf("%s: expected 403 APIError, got %v", method, err)
		}
	}
}

func TestDeleteType(t *testing.T) {
	testutil.CheckDelete(t, DeleteType, "capital asset type ID", "42", "/capital_asset_types/42")
}
