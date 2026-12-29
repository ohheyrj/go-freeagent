package emailaddresses

import (
	"slices"
	"testing"

	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestList(t *testing.T) {
	c := testutil.MockSingleGET(t, "/email_addresses", `{"email_addresses":["Jo Smith <jo@example.com>","billing@example.com"]}`)
	got, err := List(t.Context(), c)
	want := []string{"Jo Smith <jo@example.com>", "billing@example.com"}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("List = %q, %v; want %q", got, err, want)
	}
}

func TestListEmpty(t *testing.T) {
	c := testutil.MockSingleGET(t, "/email_addresses", `{"email_addresses":[]}`)
	got, err := List(t.Context(), c)
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("expected an empty list, got %#v, %v", got, err)
	}
}

func TestListErrors(t *testing.T) {
	testutil.CheckGETErrors(t, List, "/email_addresses", "email_addresses")
	c := testutil.MockSingleGET(t, "/email_addresses", `{"email_addresses":[{"email":"jo@example.com"}]}`)
	if _, err := List(t.Context(), c); err == nil {
		t.Error("accepted a non-string sender")
	}
}
