package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// njt talks to NJ Transit's developer APIs, which need a free account.
// Logins are limited to a few a day, so tokens are kept on disk.
type njt struct {
	user, pass, dir   string
	railBase, busBase string
	mu                sync.Mutex
	token             map[string]njtToken
	failedUntil       map[string]time.Time
}

type njtToken struct {
	Token string    `json:"token"`
	At    time.Time `json:"at"`
}

func newNJT(user, pass, dir string) *njt {
	if user == "" || pass == "" {
		return nil
	}
	n := &njt{user: user, pass: pass, dir: dir, railBase: "https://raildata.njtransit.com/api/GTFSRT/", busBase: "https://pcsdata.njtransit.com/api/GTFSG2/",
		token: map[string]njtToken{}, failedUntil: map[string]time.Time{}}
	if b, err := os.ReadFile(filepath.Join(dir, "njt-tokens.json")); err == nil {
		json.Unmarshal(b, &n.token)
	}
	return n
}

func (n *njt) base(api string) string {
	if api == "rail" {
		return n.railBase
	}
	return n.busBase
}

func (n *njt) post(ctx context.Context, url string, f map[string]string) ([]byte, error) {
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	for k, v := range f {
		w.WriteField(k, v)
	}
	w.Close()
	r, err := http.NewRequestWithContext(ctx, "POST", url, &b)
	if err != nil {
		return nil, err
	}
	r.Header.Set("Content-Type", w.FormDataContentType())
	res, err := web.Do(r)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	out, err := io.ReadAll(io.LimitReader(res.Body, 256<<20))
	if err != nil {
		return nil, err
	}
	// Errors are JSON, with any status; a missing or malformed token gets a bare null.
	if s := bytes.TrimSpace(out); bytes.EqualFold(s, []byte("null")) {
		return nil, errToken
	} else if len(s) > 0 && s[0] == '{' {
		var e struct{ ErrorMessage string }
		json.Unmarshal(s, &e)
		if m := strings.ToLower(e.ErrorMessage); strings.Contains(m, "token") && !strings.Contains(m, "limit") {
			return nil, errToken
		} else if m != "" {
			return nil, errors.New(e.ErrorMessage)
		}
	}
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return out, nil
}

var errToken = errors.New("invalid token")

func (n *njt) login(ctx context.Context, api string) (string, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if t := n.token[api]; t.Token != "" && t.At.In(nyc).Format("20060102") == time.Now().In(nyc).Format("20060102") {
		return t.Token, nil
	}
	if time.Now().Before(n.failedUntil[api]) {
		return "", errors.New("login refused; waiting before another try")
	}
	method := map[string]string{"rail": "getToken", "bus": "authenticateUser"}[api]
	b, err := n.post(ctx, n.base(api)+method, map[string]string{"username": n.user, "password": n.pass})
	var a struct{ Authenticated, UserToken string }
	if err == nil {
		err = json.Unmarshal(b, &a)
	}
	if err == nil && (a.UserToken == "" || !strings.EqualFold(a.Authenticated, "true")) {
		err = errors.New("login refused: wrong username or password, or no access to this API")
	}
	if err != nil {
		n.failedUntil[api] = time.Now().Add(4 * time.Hour)
		return "", err
	}
	n.token[api] = njtToken{a.UserToken, time.Now()}
	if j, err := json.Marshal(n.token); err == nil {
		os.WriteFile(filepath.Join(n.dir, "njt-tokens.json"), j, 0o600)
	}
	return a.UserToken, nil
}

func (n *njt) call(ctx context.Context, api, method string) ([]byte, error) {
	t, err := n.login(ctx, api)
	if err != nil {
		return nil, err
	}
	b, err := n.post(ctx, n.base(api)+method, map[string]string{"token": t})
	if errors.Is(err, errToken) && n.forget(api, t) {
		if t, err = n.login(ctx, api); err == nil {
			b, err = n.post(ctx, n.base(api)+method, map[string]string{"token": t})
		}
	}
	if err == nil && len(b) > 0 && b[0] == '{' {
		err = errors.New("unexpected answer")
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", method, err)
	}
	return b, nil
}

// forget drops a token that no longer works, unless it is so new that another would do no better:
// only ten logins a day are allowed. It reports whether to log in again.
func (n *njt) forget(api, token string) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.token[api].Token == token {
		if time.Since(n.token[api].At) < 3*time.Hour {
			return false
		}
		delete(n.token, api)
	}
	return true
}
