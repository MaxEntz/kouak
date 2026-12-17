// Command sim checks game balance offline: drop rates, pity and a rough
// economy over N days. It only uses the pure game package.
//
//	go run ./tools/sim -boosters 100000 -days 30
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/MaxEntz/kouak/internal/game"
)

func main() {
	n := flag.Int("boosters", 100000, "boosters à simuler par type")
	days := flag.Int("days", 30, "jours d'économie à simuler")
	seed := flag.Uint64("seed", 42, "graine aléatoire")
	flag.Parse()
	rng := rand.New(rand.NewPCG(*seed, *seed))
	now := time.Now()

	fmt.Println("== Taux de drop observés ==")
	for i := range game.Boosters {
		b := &game.Boosters[i]
		counts := map[game.Rarity]int{}
		shiny, pity, cards := 0, 0, 0
		for j := 0; j < *n; j++ {
			res := game.Open(b, pity, now, rng)
			pity = res.Pity
			for _, c := range res.Cards {
				counts[c.Species.Rarity]++
				cards++
				if c.Shiny {
					shiny++
				}
			}
		}
		fmt.Printf("%-15s (%4d plumes) ", b.Name, b.Price)
		for _, r := range game.AllRarities {
			fmt.Printf(" %s %.2f%%", r.String()[:3], float64(counts[r])/float64(cards)*100)
		}
		fmt.Printf("  shiny %.2f%%\n", float64(shiny)/float64(cards)*100)
	}

	fmt.Println("\n== Coût moyen pour compléter le Kouakdex (Booster Mare) ==")
	total := 0
	const runs = 200
	for r := 0; r < runs; r++ {
		owned := map[string]bool{}
		pity, opened := 0, 0
		for len(owned) < len(game.Catalog) && opened < 1_000_000 {
			res := game.Open(&game.Boosters[0], pity, now.Add(time.Duration(opened)*time.Hour), rng)
			pity = res.Pity
			opened++
			for _, c := range res.Cards {
				owned[c.Species.ID] = true
			}
		}
		total += opened
	}
	avg := total / runs
	fmt.Printf("%d boosters en moyenne, soit %d plumes\n", avg, avg*game.Boosters[0].Price)

	fmt.Printf("\n== Économie d'un joueur assidu sur %d jours ==\n", *days)
	// Hypothesis: 3 commons in the nest, fed with graines every 6 hours,
	// petted 4 times a day, daily claimed, plumes collected each evening.
	graines, _ := game.FoodByID("graines")
	needs := []game.Needs{{Hunger: 80, Happiness: 80}, {Hunger: 80, Happiness: 80}, {Hunger: 80, Happiness: 80}}
	plumes, spent, streak := game.StartPlumes, 0, 0
	var last time.Time
	for d := 0; d < *days; d++ {
		day := now.Add(time.Duration(d) * 24 * time.Hour)
		if r, _, ok := game.ClaimDaily(last, streak, day); ok {
			plumes += r.Plumes
			streak, last = r.Streak, day
		}
		for h := 0; h < 24; h += 6 {
			for i := range needs {
				var earned float64
				needs[i], earned = game.Settle(needs[i], game.Common, 1, false, 6*time.Hour)
				plumes += int(earned)
				needs[i].Happiness = min(100, needs[i].Happiness+game.PetHappiness)
				if nn, ok := game.Feed(needs[i], graines); ok {
					needs[i] = nn
					plumes -= graines.Price
					spent += graines.Price
				}
			}
		}
	}
	fmt.Printf("plumes finales %d (nourriture dépensée : %d), soit ~%d boosters Mare\n",
		plumes, spent, plumes/game.Boosters[0].Price)
	for i, n := range needs {
		fmt.Printf("  kouak %d : faim %.0f humeur %.0f (%s)\n", i+1, n.Hunger, n.Happiness, game.MoodOf(n).Label())
	}
}
