//go:build integration && sandboxwrites

package integration_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/company"
	"github.com/ohheyrj/go-freeagent/contacts"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// Only this test's client gets a write transport. No refresh or redirects are
// allowed, so all requests use the same token as the company check.
type writeTransport struct {
	next          http.RoundTripper
	postURL       string
	ownedURL      string
	transitionURL string
	currency      string
}

func (s *writeTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Method == http.MethodGet {
		return (sandboxTransport{next: s.next}).RoundTrip(r)
	}
	if r.Method == http.MethodPost && s.postURL != "" && r.URL.String() == s.postURL {
		s.postURL = ""
		return s.next.RoundTrip(r)
	}
	if r.Method == http.MethodPut && s.transitionURL != "" && r.URL.String() == s.transitionURL {
		s.transitionURL = ""
		return s.next.RoundTrip(r)
	}
	if (r.Method == http.MethodPut || r.Method == http.MethodDelete) && s.ownedURL != "" && r.URL.String() == s.ownedURL {
		return s.next.RoundTrip(r)
	}
	if r.Body != nil {
		r.Body.Close()
	}
	return nil, errors.New("blocked sandbox write outside disposable lifecycle")
}

func TestSandboxContactWrite(t *testing.T) {
	runSandboxWrite(t, withContact(nil))
}

type contactStep func(context.Context, *freeagent.Client, *writeTransport, string) error

type writeStep func(context.Context, *freeagent.Client, *writeTransport) error

func runSandboxWrite(t *testing.T, step writeStep) {
	t.Helper()
	if os.Getenv("FREEAGENT_SANDBOX_WRITES") != "1" {
		t.Skip("sandbox writes disabled")
	}
	token := strings.TrimSpace(os.Getenv("FREEAGENT_SANDBOX_ACCESS_TOKEN"))
	if token == "" {
		t.Fatal("export a current FREEAGENT_SANDBOX_ACCESS_TOKEN")
	}
	if err := sandboxLifecycle(t.Context(), http.DefaultTransport, token, os.Getenv("FREEAGENT_SANDBOX_COMPANY_ID"), step); err != nil {
		t.Fatal(err)
	}
}

func sandboxLifecycle(ctx context.Context, next http.RoundTripper, token, expected string, step writeStep) error {
	if validate.ID("company", expected) != nil {
		return errors.New("sandbox writes require a positive FREEAGENT_SANDBOX_COMPANY_ID")
	}
	gate := &writeTransport{next: next}
	c, err := freeagent.NewClient(freeagent.Config{BaseURL: sandboxURL, AccessToken: token, HTTPClient: &http.Client{
		Transport: gate, Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}})
	if err != nil {
		return err
	}
	info, err := company.GetInfo(ctx, c)
	if err != nil {
		return err
	}
	if err = checkCompanyID(expected, info.ID); err != nil {
		return err
	}
	gate.currency = info.Currency
	return step(ctx, c, gate)
}

var errKeepParents = errors.New("child cleanup uncertain; inspect sandbox before removing parent records")

func withContact(step contactStep) writeStep {
	return func(ctx context.Context, c *freeagent.Client, gate *writeTransport) (err error) {
		name := "SDK test " + rand.Text()
		updated := name + " updated"
		gate.postURL = sandboxURL + "/contacts"
		created, err := contacts.Create(ctx, c, contacts.CreateOptions{OrganisationName: name})
		if err != nil {
			return errors.Join(err, errors.New("check sandbox for "+name+" before retrying"))
		}
		id, err := created.ID()
		if err != nil {
			return errors.New("missing valid created ID; check sandbox for " + name)
		}
		readName := func(ctx context.Context) (string, error) {
			item, err := contacts.Get(ctx, c, id)
			if err != nil {
				return "", err
			}
			got, err := item.ID()
			if err != nil || got != id {
				return "", errors.New("unexpected sandbox contact ID")
			}
			return item.OrganisationName, nil
		}
		defer func() {
			if errors.Is(err, errKeepParents) {
				err = errors.Join(err, errors.New("retained contact "+name))
				return
			}
			cleanup, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			actual, checkErr := readName(cleanup)
			if checkErr != nil || (actual != name && actual != updated) {
				err = errors.Join(err, checkErr, errors.New("cleanup refused: could not verify ownership of "+name))
				return
			}
			gate.ownedURL = sandboxURL + "/contacts/" + id
			if deleteErr := contacts.Delete(cleanup, c, id); deleteErr != nil {
				err = errors.Join(err, deleteErr, errors.New("check sandbox for "+name))
			}
		}()
		actual, err := readName(ctx)
		if err != nil {
			return err
		}
		if actual != name {
			return errors.New("created contact marker did not match")
		}
		gate.ownedURL = sandboxURL + "/contacts/" + id
		if err = contacts.Update(ctx, c, id, contacts.UpdateOptions{OrganisationName: &updated}); err != nil {
			return err
		}
		actual, err = readName(ctx)
		if err != nil {
			return err
		}
		if actual != updated {
			return errors.New("updated contact marker did not match")
		}
		if step != nil {
			gate.ownedURL = ""
			return step(ctx, c, gate, id)
		}
		return nil
	}
}

func TestContactTransportRejectsOtherTargets(t *testing.T) {
	gate := writeTransport{ownedURL: sandboxURL + "/contacts/7", transitionURL: sandboxURL + "/invoices/9/transitions/mark_as_sent", next: testutil.Transport(func(*http.Request) (*http.Response, error) {
		t.Fatal("unexpected outbound request")
		return nil, nil
	})}
	for _, tc := range []struct{ method, url string }{
		{"POST", sandboxURL + "/contacts"},
		{"DELETE", sandboxURL + "/contacts/8"},
		{"PUT", sandboxURL + "/invoices/7"},
		{"DELETE", sandboxURL + "/invoices/9/transitions/mark_as_sent"},
		{"PUT", sandboxURL + "/invoices/8/transitions/mark_as_sent"},
		{"PUT", sandboxURL + "/invoices/9/transitions/mark_as_draft"},
		{"POST", sandboxURL + "/invoices/9/send_email"},
		{"DELETE", freeagent.DefaultBaseURL + "/contacts/7"},
		{"GET", sandboxURL + "/payroll/2026/payments/2026-01-01/mark_as_unpaid"},
	} {
		r, err := http.NewRequest(tc.method, tc.url, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := gate.RoundTrip(r); err == nil {
			t.Errorf("allowed %s %s", tc.method, tc.url)
		}
	}
}

func TestContactLifecycleOffline(t *testing.T) {
	for _, tc := range []struct {
		name, expected string
		want           []string
		success        bool
	}{
		{"missing pin", "", nil, false},
		{"wrong company", "99", []string{"GET"}, false},
		{"wrong marker", "42", []string{"GET", "POST", "GET", "GET"}, false},
		{"failed update", "42", []string{"GET", "POST", "GET", "PUT", "GET", "DELETE"}, false},
		{"success", "42", []string{"GET", "POST", "GET", "PUT", "GET", "GET", "DELETE"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			var record struct {
				Contact contacts.Contact `json:"contact"`
			}
			mock := testutil.Transport(func(r *http.Request) (*http.Response, error) {
				calls = append(calls, r.Method)
				status, body := 200, `{"company":{"id":42}}`
				if r.URL.String() != sandboxURL+"/company" {
					want := sandboxURL + "/contacts/7"
					if r.Method == "POST" {
						want = sandboxURL + "/contacts"
					}
					if r.URL.String() != want {
						t.Fatal("unexpected contact target")
					}
					if r.Body != nil {
						defer r.Body.Close()
						if r.Method == "PUT" && tc.name == "failed update" {
							status = 422
						} else if err := json.NewDecoder(r.Body).Decode(&record); err != nil {
							t.Fatal(err)
						}
					}
					record.Contact.URL = sandboxURL + "/contacts/7"
					if tc.name == "wrong marker" {
						record.Contact.OrganisationName = "not created by this test"
					}
					data, err := json.Marshal(record)
					if err != nil {
						t.Fatal(err)
					}
					body = string(data)
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			err := sandboxLifecycle(t.Context(), mock, "fake-token", tc.expected, withContact(nil))
			if (err == nil) != tc.success || !slices.Equal(calls, tc.want) {
				t.Fatalf("calls %v, error %v", calls, err)
			}
		})
	}
}
