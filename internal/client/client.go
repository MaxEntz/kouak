// Package client talks to kouak-server and manages local configuration.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/MaxEntz/kouak/internal/api"
)

// ErrUnauthorized means the token is missing or expired.
var ErrUnauthorized = errors.New("non connecté")

// Client is a thin typed wrapper over the HTTP API.
type Client struct {
	Base  string
	Token string
	HTTP  *http.Client
}

// New creates a client for a base URL such as http://1.2.3.4:7676.
func New(base, token string) *Client {
	return &Client{Base: base, Token: token, HTTP: &http.Client{Timeout: 10 * time.Second}}
}

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Base+"/api/v1"+path, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("serveur injoignable (%s)", c.Base)
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		var e api.Error
		json.NewDecoder(res.Body).Decode(&e)
		if res.StatusCode == http.StatusUnauthorized && c.Token != "" {
			return ErrUnauthorized
		}
		if e.Error == "" {
			e.Error = res.Status
		}
		return errors.New(e.Error)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}

func (c *Client) Version(ctx context.Context) (r api.VersionResponse, err error) {
	return r, c.do(ctx, "GET", "/version", nil, &r)
}

func (c *Client) Register(ctx context.Context, user, pass string) (r api.AuthResponse, err error) {
	return r, c.do(ctx, "POST", "/auth/register", api.AuthRequest{Username: user, Password: pass}, &r)
}

func (c *Client) Login(ctx context.Context, user, pass string) (r api.AuthResponse, err error) {
	return r, c.do(ctx, "POST", "/auth/login", api.AuthRequest{Username: user, Password: pass}, &r)
}

func (c *Client) Logout(ctx context.Context) error {
	return c.do(ctx, "POST", "/auth/logout", nil, nil)
}

func (c *Client) Profile(ctx context.Context) (r api.Profile, err error) {
	return r, c.do(ctx, "GET", "/me", nil, &r)
}

func (c *Client) Daily(ctx context.Context) (r api.DailyResponse, err error) {
	return r, c.do(ctx, "POST", "/daily", nil, &r)
}

func (c *Client) Collection(ctx context.Context) (r api.CollectionResponse, err error) {
	return r, c.do(ctx, "GET", "/collection", nil, &r)
}

func (c *Client) Nest(ctx context.Context) (r api.NestResponse, err error) {
	return r, c.do(ctx, "GET", "/nest", nil, &r)
}

func (c *Client) Assign(ctx context.Context, slot int, species string) (r api.NestResponse, err error) {
	return r, c.do(ctx, "POST", "/nest/assign", api.AssignRequest{Slot: slot, Species: species}, &r)
}

func (c *Client) Collect(ctx context.Context) (r api.CollectResponse, err error) {
	return r, c.do(ctx, "POST", "/nest/collect", nil, &r)
}

func (c *Client) Feed(ctx context.Context, species, food string) (r api.ActionResponse, err error) {
	return r, c.do(ctx, "POST", "/kouaks/"+url.PathEscape(species)+"/feed", api.FeedRequest{Food: food}, &r)
}

func (c *Client) Pet(ctx context.Context, species string) (r api.ActionResponse, err error) {
	return r, c.do(ctx, "POST", "/kouaks/"+url.PathEscape(species)+"/pet", nil, &r)
}

func (c *Client) Rename(ctx context.Context, species, nick string) (r api.ActionResponse, err error) {
	return r, c.do(ctx, "POST", "/kouaks/"+url.PathEscape(species)+"/rename", api.RenameRequest{Nickname: nick}, &r)
}

func (c *Client) Buy(ctx context.Context, item string, qty int) (r api.BuyResponse, err error) {
	return r, c.do(ctx, "POST", "/shop/buy", api.BuyRequest{Item: item, Qty: qty}, &r)
}

func (c *Client) Open(ctx context.Context, booster string) (r api.OpenResponse, err error) {
	return r, c.do(ctx, "POST", "/boosters/open", api.OpenRequest{Booster: booster}, &r)
}

func (c *Client) Leaderboard(ctx context.Context, by string) (r api.LeaderboardResponse, err error) {
	return r, c.do(ctx, "GET", "/leaderboard?by="+url.QueryEscape(by), nil, &r)
}

func (c *Client) Events(ctx context.Context) (r api.FeedResponse, err error) {
	return r, c.do(ctx, "GET", "/feed", nil, &r)
}

func (c *Client) Player(ctx context.Context, name string) (r api.PlayerView, err error) {
	return r, c.do(ctx, "GET", "/players/"+url.PathEscape(name), nil, &r)
}

func (c *Client) Coucou(ctx context.Context, name string) (r api.CoucouResponse, err error) {
	return r, c.do(ctx, "POST", "/players/"+url.PathEscape(name)+"/coucou", nil, &r)
}

func (c *Client) Duel(ctx context.Context, opponent, champion string) (r api.DuelResponse, err error) {
	return r, c.do(ctx, "POST", "/duels", api.DuelRequest{Opponent: opponent, Champion: champion}, &r)
}

func (c *Client) Duels(ctx context.Context) (r api.DuelsResponse, err error) {
	return r, c.do(ctx, "GET", "/duels", nil, &r)
}
