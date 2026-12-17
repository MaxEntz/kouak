package game

import (
	"math"
	"math/rand/v2"
	"testing"
	"time"
)

func testRNG() *rand.Rand { return rand.New(rand.NewPCG(1, 2)) }

func TestCatalogIsConsistent(t *testing.T) {
	for _, r := range AllRarities {
		if len(SpeciesOfRarity(r)) == 0 {
			t.Errorf("rarity %v has no species", r)
		}
	}
	for _, s := range Catalog {
		if _, ok := beats[s.Element]; !ok {
			t.Errorf("%s: unknown element %q", s.ID, s.Element)
		}
		if len([]rune(s.Hat)) > ArtWidth {
			t.Errorf("%s: hat too wide", s.ID)
		}
	}
	if _, ok := SpeciesByID(StarterSpecies); !ok {
		t.Fatal("starter species missing")
	}
}

func TestLevels(t *testing.T) {
	cases := map[int]int{0: 1, 1: 2, 2: 2, 3: 3, 44: 9, 45: 10, 1000: 10}
	for pts, want := range cases {
		if got := LevelFor(pts); got != want {
			t.Errorf("LevelFor(%d) = %d, want %d", pts, got, want)
		}
	}
	if r := ApplyDuplicate(Common, 0); !r.LeveledUp || r.Level != 2 {
		t.Errorf("first common dupe should level up: %+v", r)
	}
	if r := ApplyDuplicate(Epic, 45); r.Refund == 0 || r.Points != 45 {
		t.Errorf("maxed kouak should refund: %+v", r)
	}
}

func TestBoosterGuarantees(t *testing.T) {
	rng := testRNG()
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	ocean, _ := BoosterByID("ocean")
	for i := 0; i < 500; i++ {
		res := Open(ocean, 0, now, rng)
		if len(res.Cards) != ocean.Cards {
			t.Fatalf("got %d cards", len(res.Cards))
		}
		if last := res.Cards[len(res.Cards)-1]; last.Species.Rarity < Epic {
			t.Fatalf("last ocean card is %v", last.Species.Rarity)
		}
	}
}

func TestPity(t *testing.T) {
	mare, _ := BoosterByID("mare")
	res := Open(mare, PityThreshold-1, time.Now(), testRNG())
	if res.Cards[0].Species.Rarity < Legendary {
		t.Fatalf("pity should force a legendary, got %v", res.Cards[0].Species.Rarity)
	}
}

func TestDropRatesRoughlyMatch(t *testing.T) {
	rng := testRNG()
	mare, _ := BoosterByID("mare")
	counts := map[Rarity]int{}
	const n = 20000
	for i := 0; i < n; i++ {
		counts[rollRarity(mare.Weights, Common, rng)]++
	}
	if c := float64(counts[Common]) / n; c < 0.57 || c > 0.63 {
		t.Errorf("common rate %.3f, want ~0.60", c)
	}
}

func TestSettle(t *testing.T) {
	n, earned := Settle(Needs{100, 100}, Common, 1, false, 10*time.Hour)
	if math.Abs(n.Hunger-70) > 1e-6 || math.Abs(n.Happiness-80) > 1e-6 {
		t.Errorf("unexpected needs after 10h: %+v", n)
	}
	if earned < 45 || earned > 50.01 {
		t.Errorf("earned %.1f, want ~45-50", earned)
	}
	// A starving kouak earns nothing.
	_, earned = Settle(Needs{0, 50}, Rare, 5, false, 5*time.Hour)
	if earned != 0 {
		t.Errorf("starving kouak earned %.1f", earned)
	}
	// Offline time is capped.
	_, a := Settle(Needs{100, 100}, Common, 1, false, MaxSettle)
	_, b := Settle(Needs{100, 100}, Common, 1, false, 10*MaxSettle)
	if a != b {
		t.Errorf("settle not capped: %f vs %f", a, b)
	}
}

func TestFeed(t *testing.T) {
	g, _ := FoodByID("graines")
	if _, ok := Feed(Needs{96, 50}, g); ok {
		t.Error("feeding a full kouak should be refused")
	}
	n, ok := Feed(Needs{90, 50}, g)
	if !ok || n.Hunger != 100 {
		t.Errorf("feed should clamp to 100: %+v", n)
	}
}

func TestDaily(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	r, _, ok := ClaimDaily(time.Time{}, 0, t0)
	if !ok || r.Streak != 1 || r.Plumes != DailyBase {
		t.Fatalf("first claim: %+v", r)
	}
	if _, _, ok := ClaimDaily(t0, 1, t0.Add(time.Hour)); ok {
		t.Fatal("claim should be on cooldown")
	}
	r, _, _ = ClaimDaily(t0, 1, t0.Add(24*time.Hour))
	if r.Streak != 2 {
		t.Fatalf("streak should continue: %+v", r)
	}
	r, _, _ = ClaimDaily(t0, 5, t0.Add(72*time.Hour))
	if r.Streak != 1 {
		t.Fatalf("streak should reset: %+v", r)
	}
	r, _, _ = ClaimDaily(t0, 6, t0.Add(24*time.Hour))
	if r.Booster == "" {
		t.Fatal("7th day should give a booster")
	}
}

func TestDuelTypeAdvantage(t *testing.T) {
	fire, _ := SpeciesByID("feu")
	plant, _ := SpeciesByID("jardinier")
	if Fire.Multiplier(Plant) != TypeAdvantage || Plant.Multiplier(Fire) != 1 {
		t.Fatal("fire should beat plant")
	}
	rng := testRNG()
	wins := 0
	for i := 0; i < 1000; i++ {
		res := Duel(Fighter{fire, 1, false, MoodContent}, Fighter{plant, 1, false, MoodContent}, rng)
		if res.AttackerWon {
			wins++
		}
		if len(res.Rounds) < 2 || len(res.Rounds) > 3 {
			t.Fatalf("best of 3 had %d rounds", len(res.Rounds))
		}
	}
	if wins < 900 {
		t.Errorf("epic fire vs uncommon plant won only %d/1000", wins)
	}
}

func TestArtWidth(t *testing.T) {
	for i := range Catalog {
		for f := 0; f < 20; f++ {
			for _, l := range Art(&Catalog[i], ArtOptions{Frame: f, Level: 10}) {
				if len([]rune(l)) != ArtWidth {
					t.Fatalf("%s frame %d: line %q has width %d", Catalog[i].ID, f, l, len([]rune(l)))
				}
			}
		}
	}
}

func TestAchievements(t *testing.T) {
	got := NewlyUnlocked(map[string]int{StatBoosters: 1}, map[string]bool{})
	if len(got) != 1 || got[0].ID != "premier_booster" {
		t.Fatalf("got %+v", got)
	}
	if len(NewlyUnlocked(map[string]int{StatBoosters: 1}, map[string]bool{"premier_booster": true})) != 0 {
		t.Fatal("already unlocked achievement returned again")
	}
}
