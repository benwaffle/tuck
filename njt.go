package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	return do(r)
}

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
	var a struct{ Authenticated, UserToken, ErrorMessage string }
	if err == nil {
		err = json.Unmarshal(b, &a)
	}
	if err == nil && (a.UserToken == "" || !strings.EqualFold(a.Authenticated, "true")) {
		err = fmt.Errorf("login refused: %s", a.ErrorMessage)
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
	if err == nil && len(b) > 0 && b[0] == '{' { // errors arrive as JSON with status 200
		var e struct{ ErrorMessage string }
		json.Unmarshal(b, &e)
		return nil, fmt.Errorf("%s: %s", method, e.ErrorMessage)
	}
	return b, err
}
