package estimates

import (
	"errors"
	"net/http"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

const textPath = "/estimates/default_additional_text"

func TestGetDefaultAdditionalText(t *testing.T) {
	for _, want := range []string{"Please respond within 21 working days", ""} {
		c := testutil.MockSingleGET(t, textPath, `{"default_additional_text":"`+want+`"}`)
		if got, err := GetDefaultAdditionalText(t.Context(), c); err != nil || got != want {
			t.Errorf("got %q, %v; want %q", got, err, want)
		}
	}
	for _, body := range []string{"{}", " { } "} {
		if got, err := GetDefaultAdditionalText(t.Context(), testutil.MockSingleGET(t, textPath, body)); err != nil || got != "" {
			t.Errorf("body %q: got %q, %v; want empty text and nil error", body, got, err)
		}
	}
	for _, body := range []string{"", "{", "null", "[]", "{\"other\":1}", "{\"default_additional_text\":null}", "{\"default_additional_text\":42}"} {
		if _, err := GetDefaultAdditionalText(t.Context(), testutil.MockSingleGET(t, textPath, body)); err == nil {
			t.Errorf("accepted invalid response %q", body)
		}
	}
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusForbidden, Body: http.NoBody}, nil
	})}}
	_, err := GetDefaultAdditionalText(t.Context(), c)
	var apiErr *freeagent.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("expected HTTP 403 APIError, got %v", err)
	}
}

func TestSetDefaultAdditionalText(t *testing.T) {
	for _, text := range []string{"Respond to this quote within 7 days", ""} {
		body := `{"default_additional_text":"` + text + `"}`
		c := mock(t, http.MethodPut, textPath, body, http.StatusOK, "", body)
		if err := SetDefaultAdditionalText(t.Context(), c, text); err != nil {
			t.Error(err)
		}
	}
	checkForbidden(t, http.MethodPut, func(c *freeagent.Client) error { return SetDefaultAdditionalText(t.Context(), c, "x") })
}

func TestDeleteDefaultAdditionalText(t *testing.T) {
	c := mock(t, http.MethodDelete, textPath, "", http.StatusOK, "", "")
	if err := DeleteDefaultAdditionalText(t.Context(), c); err != nil {
		t.Error(err)
	}
	checkForbidden(t, http.MethodDelete, func(c *freeagent.Client) error { return DeleteDefaultAdditionalText(t.Context(), c) })
}
