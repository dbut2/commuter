package strava

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestHTTPClient_SavesRefreshedToken(t *testing.T) {
	var refreshes atomic.Int32
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := refreshes.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"access_token":"new-%d","refresh_token":"rotated-%d","token_type":"Bearer","expires_in":21600}`, n, n)
	}))
	defer tokenSrv.Close()

	var gotAuth string
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
	}))
	defer apiSrv.Close()

	a := &Auth{cfg: &oauth2.Config{ClientID: "id", ClientSecret: "secret", Endpoint: oauth2.Endpoint{TokenURL: tokenSrv.URL}}}
	expired := &oauth2.Token{AccessToken: "old", RefreshToken: "refresh", TokenType: "Bearer", Expiry: time.Now().Add(-time.Hour)}

	var saved []*oauth2.Token
	client := a.HTTPClient(context.Background(), expired, func(tok *oauth2.Token) error {
		saved = append(saved, tok)
		return nil
	})

	for range 2 {
		resp, err := client.Get(apiSrv.URL)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
	}

	if refreshes.Load() != 1 {
		t.Fatalf("refreshes = %d, want 1", refreshes.Load())
	}
	if len(saved) != 1 {
		t.Fatalf("saved %d tokens, want 1", len(saved))
	}
	if saved[0].AccessToken != "new-1" || saved[0].RefreshToken != "rotated-1" {
		t.Fatalf("saved token = %+v", saved[0])
	}
	if gotAuth != "Bearer new-1" {
		t.Fatalf("Authorization = %q", gotAuth)
	}
}

func TestHTTPClient_ValidTokenNotSaved(t *testing.T) {
	apiSrv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer apiSrv.Close()

	a := &Auth{cfg: &oauth2.Config{Endpoint: oauth2.Endpoint{TokenURL: "http://unused.invalid"}}}
	valid := &oauth2.Token{AccessToken: "ok", TokenType: "Bearer", Expiry: time.Now().Add(time.Hour)}

	client := a.HTTPClient(context.Background(), valid, func(*oauth2.Token) error {
		t.Fatal("save called for a valid token")
		return nil
	})
	resp, err := client.Get(apiSrv.URL)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRevoked(t *testing.T) {
	const refreshRefused = `{"message":"Bad Request","errors":[{"resource":"RefreshToken","field":"refresh_token","code":"invalid"}]}`
	const secretRefused = `{"message":"Unauthorized","errors":[{"resource":"Application","field":"client_secret","code":"invalid"}]}`
	for name, tc := range map[string]struct {
		expired bool
		status  int
		body    string
		revoked bool
		err     bool
	}{
		"still connected":       {status: 200, body: `{"id":1}`},
		"access token refused":  {status: 401, revoked: true},
		"refresh token refused": {expired: true, status: 400, body: refreshRefused, revoked: true},
		"client secret refused": {expired: true, status: 401, body: secretRefused, err: true},
		"rate limited":          {status: 429, err: true},
		"outage":                {status: 503, err: true},
		"outage while renewing": {expired: true, status: 503, err: true},
		"network down":          {err: true},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
				if tc.status == 0 {
					return nil, errors.New("no network")
				}
				return &http.Response{StatusCode: tc.status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(tc.body)), Request: r}, nil
			})})
			tok := &oauth2.Token{AccessToken: "a", RefreshToken: "r", Expiry: time.Now().Add(time.Hour)}
			if tc.expired {
				tok.Expiry = time.Now().Add(-time.Hour)
			}
			revoked, err := NewAuth("id", "secret", "").Revoked(ctx, tok, func(*oauth2.Token) error { return nil })
			if revoked != tc.revoked || (err != nil) != tc.err {
				t.Fatalf("revoked %v, err %v", revoked, err)
			}
		})
	}
}
