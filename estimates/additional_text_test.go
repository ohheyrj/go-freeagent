package estimates

import (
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
	testutil.CheckGETErrors(t, GetDefaultAdditionalText, textPath, "default_additional_text")
}

func TestUpdateDefaultAdditionalText(t *testing.T) {
	for _, want := range []string{"Respond to this quote within 7 days", ""} {
		body := `{"default_additional_text":"` + want + `"}`
		c := mock(t, http.MethodPut, textPath, body, http.StatusOK, "", body)
		if got, err := UpdateDefaultAdditionalText(t.Context(), c, want); err != nil || got != want {
			t.Errorf("got %q, %v; want %q", got, err, want)
		}
	}
	for _, body := range []string{"{", "{}"} {
		c := mock(t, http.MethodPut, textPath, `{"default_additional_text":"x"}`, http.StatusOK, "", body)
		_, err := UpdateDefaultAdditionalText(t.Context(), c, "x")
		checkError(t, err, "update default additional text")
	}
	checkForbidden(t, http.MethodPut, func(c *freeagent.Client) error {
		_, err := UpdateDefaultAdditionalText(t.Context(), c, "x")
		return err
	})
}

func TestDeleteDefaultAdditionalText(t *testing.T) {
	c := mock(t, http.MethodDelete, textPath, "", http.StatusOK, "", "")
	if err := DeleteDefaultAdditionalText(t.Context(), c); err != nil {
		t.Error(err)
	}
	checkForbidden(t, http.MethodDelete, func(c *freeagent.Client) error { return DeleteDefaultAdditionalText(t.Context(), c) })
}
