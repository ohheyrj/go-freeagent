package properties

import (
	"testing"

	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestInvalidWritesMakeNoRequests(t *testing.T) {
	c := testutil.NoRequests(t)
	for _, address := range []string{"", " \t\n"} {
		if _, err := Create(t.Context(), c, CreateOptions{Address1: address, Town: "London"}); err == nil {
			t.Errorf("create accepted address1 %q", address)
		}
		if _, err := Update(t.Context(), c, "6", UpdateOptions{Address1: &address}); err == nil {
			t.Errorf("update accepted address1 %q", address)
		}
	}
	if _, err := Update(t.Context(), c, "6", UpdateOptions{}); err == nil {
		t.Error("accepted empty update")
	}
	town := "London"
	for _, id := range []string{"", "0", "-1", "6/1", "/properties/6"} {
		if _, err := Update(t.Context(), c, id, UpdateOptions{Town: &town}); err == nil {
			t.Errorf("update accepted ID %q", id)
		}
	}
}
