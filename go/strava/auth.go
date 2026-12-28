package strava

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

var stravaEndpoint = oauth2.Endpoint{
	AuthURL:  "https://www.strava.com/oauth/authorize",
	TokenURL: "https://www.strava.com/oauth/token",
}

const athleteURL = "https://www.strava.com/api/v3/athlete"

type Auth struct {
	cfg *oauth2.Config
}

func NewAuth(clientID, clientSecret, baseURL string) *Auth {
	return &Auth{cfg: &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint:     stravaEndpoint,
		RedirectURL:  "https://strava.dbut.dev/commuter",

		Scopes: []string{"read,activity:read_all,activity:write"},
	}}
}

func (a *Auth) SetRedirectURL(u string) { a.cfg.RedirectURL = u }

func (a *Auth) AuthURL(state string) string {
	return a.cfg.AuthCodeURL(state, oauth2.SetAuthURLParam("approval_prompt", "auto"))
}

func (a *Auth) Exchange(ctx context.Context, code string) (*oauth2.Token, error) {
	return a.cfg.Exchange(ctx, code)
}

func (a *Auth) HTTPClient(ctx context.Context, tok *oauth2.Token, save func(*oauth2.Token) error) *http.Client {
	src := &savingSource{src: a.cfg.TokenSource(ctx, tok), save: save}
	client := oauth2.NewClient(ctx, oauth2.ReuseTokenSource(tok, src))
	client.Transport = &rateLimitTransport{base: client.Transport, now: time.Now}
	return client
}

// Revoked asks Strava whether the athlete has withdrawn access. Any answer that
// doesn't settle it, such as an outage or a rejected client secret, is an error.
func (a *Auth) Revoked(ctx context.Context, tok *oauth2.Token, save func(*oauth2.Token) error) (bool, error) {
	client := a.HTTPClient(ctx, tok, save)
	client.Timeout = 10 * time.Second
	resp, err := client.Get(athleteURL)
	if refused := (*oauth2.RetrieveError)(nil); errors.As(err, &refused) && bytes.Contains(refused.Body, []byte(`"RefreshToken"`)) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	defer func() { _ = resp.Body.Close() }()
	switch resp.StatusCode {
	case http.StatusOK:
		return false, nil
	case http.StatusUnauthorized:
		return true, nil
	default:
		return false, fmt.Errorf("strava athlete: status %d", resp.StatusCode)
	}
}

type savingSource struct {
	src  oauth2.TokenSource
	save func(*oauth2.Token) error
}

func (s *savingSource) Token() (*oauth2.Token, error) {
	tok, err := s.src.Token()
	if err != nil {
		return nil, err
	}
	if err := s.save(tok); err != nil {
		return nil, err
	}
	return tok, nil
}

type stravaAthlete struct {
	ID        int64  `json:"id"`
	FirstName string `json:"firstname"`
	LastName  string `json:"lastname"`
}

func (a *Auth) Athlete(ctx context.Context, tok *oauth2.Token) (int64, string, error) {
	resp, err := a.cfg.Client(ctx, tok).Get(athleteURL)
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return 0, "", fmt.Errorf("strava athlete: status %d", resp.StatusCode)
	}
	var ath stravaAthlete
	if err := json.NewDecoder(resp.Body).Decode(&ath); err != nil {
		return 0, "", err
	}
	name := strings.TrimSpace(ath.FirstName + " " + ath.LastName)
	return ath.ID, name, nil
}
