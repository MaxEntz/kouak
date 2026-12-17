package server

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/MaxEntz/kouak/internal/api"
	"github.com/MaxEntz/kouak/internal/game"
	"github.com/MaxEntz/kouak/internal/store"
)

type testEnv struct {
	t   *testing.T
	srv *httptest.Server
	now time.Time
}

func newEnv(t *testing.T) *testEnv {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	env := &testEnv{t: t, now: time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)}
	s := New(st, slog.New(slog.NewTextHandler(io.Discard, nil)))
	s.Now = func() time.Time { return env.now }
	var n uint64
	s.NewRNG = func() *rand.Rand { n++; return rand.New(rand.NewChaCha8(seedFrom(n))) }
	s.limiter = nil
	env.srv = httptest.NewServer(s.Handler())
	t.Cleanup(env.srv.Close)
	return env
}

// call performs a request and decodes the response into out. It returns the status.
func (e *testEnv) call(method, path, token string, body, out any) int {
	e.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, e.srv.URL+path, &buf)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil && res.StatusCode < 300 {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			e.t.Fatal(err)
		}
	}
	return res.StatusCode
}

func (e *testEnv) register(name string) string {
	e.t.Helper()
	var auth api.AuthResponse
	if st := e.call("POST", "/api/v1/auth/register", "", api.AuthRequest{Username: name, Password: "coincoin"}, &auth); st != 200 {
		e.t.Fatalf("register %s: status %d", name, st)
	}
	return auth.Token
}

func TestFullGameLoop(t *testing.T) {
	e := newEnv(t)
	tok := e.register("canard")

	// Duplicate username and bad login.
	if st := e.call("POST", "/api/v1/auth/register", "", api.AuthRequest{Username: "CANARD", Password: "xxxxxx"}, nil); st != http.StatusConflict {
		t.Fatalf("duplicate username: %d", st)
	}
	if st := e.call("POST", "/api/v1/auth/login", "", api.AuthRequest{Username: "canard", Password: "nope"}, nil); st != http.StatusUnauthorized {
		t.Fatalf("bad password: %d", st)
	}
	if st := e.call("GET", "/api/v1/me", "", nil, nil); st != http.StatusUnauthorized {
		t.Fatalf("anonymous /me: %d", st)
	}

	var me api.Profile
	e.call("GET", "/api/v1/me", tok, nil, &me)
	if me.Plumes != game.StartPlumes || me.Inventory["mare"] != 1 || me.Score != 1 {
		t.Fatalf("starting profile: %+v", me)
	}

	// Open the free booster: uses the inventory, not plumes.
	var open api.OpenResponse
	if st := e.call("POST", "/api/v1/boosters/open", tok, api.OpenRequest{Booster: "mare"}, &open); st != 200 {
		t.Fatalf("open: %d", st)
	}
	if !open.UsedItem || len(open.Cards) != 3 || open.Plumes < game.StartPlumes {
		t.Fatalf("open result: %+v", open)
	}
	if len(open.Unlocked) == 0 {
		t.Fatal("first booster should unlock an achievement")
	}

	// Time passes: needs decay and plumes accrue.
	e.now = e.now.Add(6 * time.Hour)
	var nest api.NestResponse
	e.call("GET", "/api/v1/nest", tok, nil, &nest)
	if len(nest.Kouaks) == 0 || nest.Pending <= 0 {
		t.Fatalf("nest after 6h: %+v", nest)
	}
	first := nest.Kouaks[0]
	if first.Hunger >= game.StartHunger {
		t.Fatalf("hunger did not decay: %v", first.Hunger)
	}

	var fed api.ActionResponse
	if st := e.call("POST", "/api/v1/kouaks/"+first.Species+"/feed", tok, api.FeedRequest{Food: "graines"}, &fed); st != 200 {
		t.Fatalf("feed: %d", st)
	}
	if fed.Kouak.Hunger <= first.Hunger {
		t.Fatalf("feeding did not help: %v -> %v", first.Hunger, fed.Kouak.Hunger)
	}
	if st := e.call("POST", "/api/v1/kouaks/"+first.Species+"/pet", tok, nil, nil); st != 200 {
		t.Fatalf("pet: %d", st)
	}
	if st := e.call("POST", "/api/v1/kouaks/"+first.Species+"/pet", tok, nil, nil); st != http.StatusConflict {
		t.Fatalf("pet cooldown: %d", st)
	}

	var col api.CollectResponse
	e.call("POST", "/api/v1/nest/collect", tok, nil, &col)
	if col.Collected <= 0 {
		t.Fatalf("collect: %+v", col)
	}

	var daily api.DailyResponse
	if st := e.call("POST", "/api/v1/daily", tok, nil, &daily); st != 200 || daily.Streak != 1 {
		t.Fatalf("daily: %d %+v", st, daily)
	}
	if st := e.call("POST", "/api/v1/daily", tok, nil, nil); st != http.StatusConflict {
		t.Fatalf("daily twice: %d", st)
	}

	// Nest management: empty slot 0, then put the starter back.
	e.call("POST", "/api/v1/nest/assign", tok, api.AssignRequest{Slot: 0, Species: ""}, &nest)
	for _, k := range nest.Kouaks {
		if *k.NestSlot == 0 {
			t.Fatal("slot 0 should be empty")
		}
	}
	if st := e.call("POST", "/api/v1/nest/assign", tok, api.AssignRequest{Slot: 0, Species: "classique"}, &nest); st != 200 {
		t.Fatalf("assign: %d", st)
	}

	// Social: a second player, duel and coucou.
	tok2 := e.register("colvert")
	var duel api.DuelResponse
	if st := e.call("POST", "/api/v1/duels", tok, api.DuelRequest{Opponent: "colvert"}, &duel); st != 200 {
		t.Fatalf("duel: %d", st)
	}
	if n := len(duel.Duel.Rounds); n < 2 || n > 3 || duel.Duel.Trophies == 0 {
		t.Fatalf("duel result: %+v", duel.Duel)
	}
	var coucou api.CoucouResponse
	if st := e.call("POST", "/api/v1/players/canard/coucou", tok2, nil, &coucou); st != 200 || coucou.Gained == 0 {
		t.Fatalf("coucou: %d", st)
	}
	if st := e.call("POST", "/api/v1/players/canard/coucou", tok2, nil, nil); st != http.StatusConflict {
		t.Fatalf("coucou twice: %d", st)
	}

	var board api.LeaderboardResponse
	e.call("GET", "/api/v1/leaderboard?by=score", tok2, nil, &board)
	if len(board.Entries) != 2 || board.Entries[0].Username != "canard" || board.Me.Username != "colvert" {
		t.Fatalf("leaderboard: %+v", board)
	}

	var feed api.FeedResponse
	e.call("GET", "/api/v1/feed", tok, nil, &feed)
	if len(feed.Events) < 3 {
		t.Fatalf("feed should have join + duel events: %+v", feed)
	}

	// Shop: buying more than we can afford fails.
	if st := e.call("POST", "/api/v1/shop/buy", tok, api.BuyRequest{Item: "caviar", Qty: 99}, nil); st != http.StatusPaymentRequired {
		t.Fatalf("expensive buy: %d", st)
	}
	var buy api.BuyResponse
	if st := e.call("POST", "/api/v1/shop/buy", tok, api.BuyRequest{Item: "graines", Qty: 2}, &buy); st != 200 {
		t.Fatalf("buy: %d", st)
	}

	e.call("POST", "/api/v1/auth/logout", tok, nil, nil)
	if st := e.call("GET", "/api/v1/me", tok, nil, nil); st != http.StatusUnauthorized {
		t.Fatalf("token should be revoked: %d", st)
	}
}

func TestStarvingKouakSulks(t *testing.T) {
	e := newEnv(t)
	tok := e.register("oublieux")
	e.now = e.now.Add(48 * time.Hour)
	var nest api.NestResponse
	e.call("GET", "/api/v1/nest", tok, nil, &nest)
	if nest.Kouaks[0].Mood != string(game.MoodBoude) || nest.Kouaks[0].IncomeHour != 0 {
		t.Fatalf("starving kouak should sulk: %+v", nest.Kouaks[0])
	}
}

func TestNicknameRejectsTerminalEscapes(t *testing.T) {
	e := newEnv(t)
	tok := e.register("hacker")
	for _, bad := range []string{"\x1b[31mrouge", "a\u009b2J", "x‮y", "tab\there"} {
		if st := e.call("POST", "/api/v1/kouaks/classique/rename", tok, api.RenameRequest{Nickname: bad}, nil); st != http.StatusBadRequest {
			t.Errorf("nickname %q accepted (%d)", bad, st)
		}
	}
	if st := e.call("POST", "/api/v1/kouaks/classique/rename", tok, api.RenameRequest{Nickname: "Coin Coin ✦"}, nil); st != 200 {
		t.Errorf("valid nickname refused: %d", st)
	}
}
