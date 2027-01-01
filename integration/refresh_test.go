//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/company"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

// Only literal assignments are supported. Never evaluate shell code or interpolate
// tokens into replacement expressions, error messages or test output.
var literal = regexp.MustCompile(`^[A-Za-z0-9._~+/=-]+$`)

type sandboxStore struct {
	path   string
	tokens freeagent.Tokens
}

func assignment(data []byte, key string) ([]int, error) {
	re := regexp.MustCompile(`(?m)^[ \t]*(?:export[ \t]+)?FREEAGENT_` + key + `[ \t]*=([^\r\n]*)`)
	matches := re.FindAllSubmatchIndex(data, 2)
	if len(matches) != 1 {
		return nil, fmt.Errorf("expected one FREEAGENT_%s assignment", key)
	}
	start, end := matches[0][2], matches[0][3]
	value := bytes.TrimSpace(data[start:end])
	if len(value) >= 2 && (value[0] == '\'' || value[0] == '"') && value[0] == value[len(value)-1] {
		value = value[1 : len(value)-1]
	}
	if !literal.Match(value) {
		return nil, fmt.Errorf("expected a literal FREEAGENT_%s value", key)
	}
	start += bytes.Index(data[start:end], value)
	return []int{start, start + len(value)}, nil
}

func readCredentials(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("expected a regular .envrc file, not a symlink")
	}
	return os.ReadFile(path)
}

func refreshConfig(path string) (freeagent.Config, error) {
	var cfg freeagent.Config
	data, err := readCredentials(path)
	if err != nil {
		return cfg, err
	}
	for key, dst := range map[string]*string{"CLIENT_ID": &cfg.ClientID, "CLIENT_SECRET": &cfg.ClientSecret, "SANDBOX_ACCESS_TOKEN": &cfg.AccessToken, "SANDBOX_REFRESH_TOKEN": &cfg.RefreshToken} {
		span, err := assignment(data, key)
		if err != nil {
			return freeagent.Config{}, err
		}
		*dst = string(data[span[0]:span[1]])
	}
	cfg.TokenStore = &sandboxStore{path: path, tokens: freeagent.Tokens{AccessToken: cfg.AccessToken, RefreshToken: cfg.RefreshToken}}
	return cfg, nil
}

func (s *sandboxStore) Save(ctx context.Context, tokens freeagent.Tokens) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	original, err := readCredentials(s.path)
	if err != nil {
		return err
	}
	data := bytes.Clone(original)
	for _, field := range []struct{ key, old, next string }{
		{"SANDBOX_ACCESS_TOKEN", s.tokens.AccessToken, tokens.AccessToken},
		{"SANDBOX_REFRESH_TOKEN", s.tokens.RefreshToken, tokens.RefreshToken},
	} {
		span, err := assignment(data, field.key)
		if err != nil {
			return err
		}
		if string(data[span[0]:span[1]]) != field.old {
			return errors.New("sandbox tokens changed during refresh; refusing to overwrite")
		}
		if !literal.MatchString(field.next) {
			return errors.New("unexpected sandbox token format")
		}
		data = append(append(data[:span[0]:span[0]], field.next...), data[span[1]:]...)
	}
	// Stage privately in the same directory so replacement is atomic.
	f, err := os.CreateTemp(filepath.Dir(s.path), ".envrc.sandbox-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	current, err := readCredentials(s.path)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, original) {
		return errors.New(".envrc changed during refresh; refusing to overwrite")
	}
	if err = os.Rename(f.Name(), s.path); err != nil {
		return err
	}
	s.tokens = tokens
	return nil
}

const fakeEnv = `export FREEAGENT_CLIENT_ID=app
export FREEAGENT_CLIENT_SECRET=secret
export FREEAGENT_ACCESS_TOKEN=live
export FREEAGENT_REFRESH_TOKEN=live-refresh
export FREEAGENT_SANDBOX_ACCESS_TOKEN="expired"
export FREEAGENT_SANDBOX_REFRESH_TOKEN='old-refresh'
`

func TestSandboxRefresh(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".envrc")
	if err := os.WriteFile(path, []byte(fakeEnv), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := refreshConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	c, err := newSandboxClient(cfg, testutil.Transport(func(req *http.Request) (*http.Response, error) {
		calls++
		status, body := 200, ""
		switch calls {
		case 1:
			if req.Method != "GET" || req.URL.String() != sandboxURL+"/company" || req.Header.Get("Authorization") != "Bearer expired" {
				t.Error("wrong original request")
			}
			status = 401
		case 2:
			defer req.Body.Close()
			id, secret, ok := req.BasicAuth()
			if req.Method != "POST" || req.URL.String() != sandboxURL+"/token_endpoint" || !ok || id != "app" || secret != "secret" || req.PostFormValue("grant_type") != "refresh_token" || req.PostFormValue("refresh_token") != "old-refresh" {
				t.Error("wrong refresh request")
			}
			body = `{"access_token":"fresh","refresh_token":"rotated"}`
		case 3:
			if req.Method != "GET" || req.Header.Get("Authorization") != "Bearer fresh" {
				t.Error("wrong retry")
			}
			body = `{"company":{"id":123}}`
		default:
			return nil, errors.New("unexpected request")
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := company.GetInfo(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	want := strings.NewReplacer("expired", "fresh", "old-refresh", "rotated").Replace(fakeEnv)
	if err != nil || calls != 3 || string(data) != want {
		t.Fatal("refresh did not preserve unrelated settings and rotate sandbox tokens")
	}
}

func TestSandboxStoreRefusesUnsafeChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".envrc")
	for _, text := range []string{fakeEnv + "FREEAGENT_SANDBOX_ACCESS_TOKEN=duplicate\n", strings.Replace(fakeEnv, "expired", "${OTHER}", 1), ""} {
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := refreshConfig(path); err == nil {
			t.Error("accepted ambiguous, nonliteral or missing credentials")
		}
	}
	if err := os.WriteFile(path, []byte(fakeEnv), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := refreshConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(fakeEnv, "expired", "different", 1)
	if err := os.WriteFile(path, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	if err := cfg.TokenStore.Save(t.Context(), freeagent.Tokens{AccessToken: "new", RefreshToken: "new-refresh"}); err == nil {
		t.Error("overwrote changed credentials")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != changed {
		t.Fatal("modified credentials after save failure")
	}
}
