// Command kouak is the terminal client of Kouak.
//
//	kouak                 ouvre l'interface
//	kouak server <ip>     choisit le serveur
//	kouak status          résumé rapide
//	kouak prompt          mini statut pour ton PS1
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/MaxEntz/kouak/internal/api"
	"github.com/MaxEntz/kouak/internal/client"
	"github.com/MaxEntz/kouak/internal/game"
	"github.com/MaxEntz/kouak/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

// Version is set at link time.
var Version = "dev"

const usage = `kouak — élève tes kouaks depuis ton terminal

Usage :
  kouak                    ouvre l'interface (connexion / inscription si besoin)
  kouak server [adresse]   affiche ou change le serveur (une IP suffit : kouak server 191.96.88.154)
  kouak status             résumé de ton nid
  kouak daily              récupère la récompense quotidienne
  kouak collect            récolte les plumes du nid
  kouak feed [nourriture]  nourrit les kouaks affamés du nid (défaut : graines)
  kouak open [booster]     ouvre un booster sans animation (mare, etang, ocean)
  kouak prompt             mini statut pour ton prompt shell (instantané, mis en cache)
  kouak logout             se déconnecter
  kouak version            version du client

Prompt zsh :   PROMPT='$(kouak prompt) '$PROMPT   (avec setopt PROMPT_SUBST)
Prompt bash :  PS1='$(kouak prompt) '$PS1
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "kouak:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
		args = args[1:]
	}
	if cmd == "prompt" {
		return prompt(args)
	}
	cfg, err := client.LoadConfig()
	if err != nil {
		return err
	}
	switch cmd {
	case "", "login", "register", "play":
		p := tea.NewProgram(tui.New(cfg), tea.WithAltScreen())
		_, err := p.Run()
		return err
	case "server":
		return setServer(cfg, args)
	case "logout":
		if cfg.Token != "" {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			client.New(cfg.Server, cfg.Token).Logout(ctx)
		}
		cfg.Token = ""
		clearPromptCache()
		fmt.Println("Déconnecté. À bientôt dans la mare !")
		return cfg.Save()
	case "version", "-v", "--version":
		fmt.Println("kouak", Version, "(api", api.Version+")")
		return nil
	case "help", "-h", "--help":
		fmt.Print(usage)
		return nil
	}

	if cfg.Token == "" {
		return fmt.Errorf("non connecté : lance `kouak` pour te connecter")
	}
	c := client.New(cfg.Server, cfg.Token)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	switch cmd {
	case "status":
		return status(ctx, c)
	case "daily":
		r, err := c.Daily(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("+%d plumes ! Série : %d jour(s). Total : %d plumes.\n", r.Gained, r.Streak, r.Plumes)
		if r.Booster != "" {
			fmt.Println("Bonus : un Booster Mare offert !")
		}
		printUnlocked(r.Unlocked)
	case "collect":
		r, err := c.Collect(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("Récolté : %d plumes. Total : %d.\n", r.Collected, r.Plumes)
	case "feed":
		food := "graines"
		if len(args) > 0 {
			food = args[0]
		}
		return feedAll(ctx, c, food)
	case "open":
		b := "mare"
		if len(args) > 0 {
			b = args[0]
		}
		r, err := c.Open(ctx, b)
		if err != nil {
			return err
		}
		for _, card := range r.Cards {
			sp, _ := game.SpeciesByID(card.Species)
			tag := "doublon"
			switch {
			case card.New:
				tag = "NOUVEAU"
			case card.Refund > 0:
				tag = fmt.Sprintf("+%d plumes (niveau max)", card.Refund)
			case card.LeveledUp:
				tag = fmt.Sprintf("niveau %d !", card.Level)
			}
			shiny := ""
			if card.Shiny {
				shiny = " ✦ SHINY ✦"
			}
			fmt.Printf("  %-6s %-20s %-11s %s%s\n", strings.Repeat("★", sp.Rarity.Stars()), sp.Name, sp.Rarity, tag, shiny)
		}
		fmt.Printf("Plumes restantes : %d\n", r.Plumes)
		printUnlocked(r.Unlocked)
	default:
		fmt.Print(usage)
		return fmt.Errorf("commande inconnue : %s", cmd)
	}
	clearPromptCache()
	return nil
}

func setServer(cfg *client.Config, args []string) error {
	if len(args) == 0 {
		fmt.Println(cfg.Server)
		return nil
	}
	addr, err := client.NormalizeServer(args[0])
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	v, err := client.New(addr, "").Version(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "attention : %v (enregistré quand même)\n", err)
	} else {
		fmt.Printf("Serveur joignable (api %s, serveur %s).\n", v.API, v.Server)
		if v.API != api.Version {
			fmt.Fprintln(os.Stderr, "attention : version d'API différente, mets ton client à jour.")
		}
		if v.Motd != "" {
			fmt.Println("»", v.Motd)
		}
	}
	if addr != cfg.Server {
		cfg.Token = "" // a token is only valid on the server that issued it
	}
	cfg.Server = addr
	clearPromptCache()
	fmt.Println("Serveur :", addr)
	return cfg.Save()
}

func status(ctx context.Context, c *client.Client) error {
	p, err := c.Profile(ctx)
	if err != nil {
		return err
	}
	n, err := c.Nest(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("%s — %d plumes · série %dj · %d trophées · score %d\n", p.Username, p.Plumes, p.Streak, p.Trophies, p.Score)
	for _, k := range n.Kouaks {
		sp, _ := game.SpeciesByID(k.Species)
		name := sp.Name
		if k.Nickname != "" {
			name = k.Nickname
		}
		fmt.Printf("  %s %-20s niv.%-2d faim %3.0f%%  humeur %3.0f%%  %-7s +%.1f/h\n",
			faceOf(game.Mood(k.Mood)), name, k.Level, k.Hunger, k.Happiness, game.Mood(k.Mood).Label(), k.IncomeHour)
	}
	fmt.Printf("À récolter : %d plumes\n", n.Pending)
	if p.NextDaily.IsZero() || time.Now().After(p.NextDaily) {
		fmt.Println("Récompense quotidienne disponible : kouak daily")
	}
	return nil
}

func feedAll(ctx context.Context, c *client.Client, food string) error {
	if _, ok := game.FoodByID(food); !ok {
		var ids []string
		for _, f := range game.Foods {
			ids = append(ids, f.ID)
		}
		return fmt.Errorf("nourriture inconnue %q (choix : %s)", food, strings.Join(ids, ", "))
	}
	n, err := c.Nest(ctx)
	if err != nil {
		return err
	}
	sort.Slice(n.Kouaks, func(i, j int) bool { return n.Kouaks[i].Hunger < n.Kouaks[j].Hunger })
	fed := 0
	for _, k := range n.Kouaks {
		if k.Hunger >= game.FullThreshold {
			continue
		}
		r, err := c.Feed(ctx, k.Species, food)
		if err != nil {
			fmt.Println(" ✗", err)
			continue
		}
		fed++
		fmt.Println(" ✓", r.Message)
		printUnlocked(r.Unlocked)
	}
	if fed == 0 {
		fmt.Println("Personne n'a faim. Tes kouaks sont repus !")
	}
	return nil
}

func printUnlocked(as []api.Achievement) {
	for _, a := range as {
		fmt.Printf("★ Succès débloqué : %s (+%d plumes)\n", a.Name, a.Reward)
	}
}

func faceOf(m game.Mood) string {
	switch m {
	case game.MoodRavi:
		return "<(^)"
	case game.MoodContent:
		return "<(o)"
	case game.MoodTriste:
		return "<(T)"
	}
	return "<(`)"
}

// ---- prompt ----

const promptTTL = 3 * time.Minute

func promptCache() string {
	d, err := client.CacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "prompt.txt")
}

func clearPromptCache() {
	if p := promptCache(); p != "" {
		os.Remove(p)
	}
}

// prompt prints the cached status instantly. When the cache is stale it
// spawns `kouak prompt --refresh` in the background so the shell never waits.
func prompt(args []string) error {
	path := promptCache()
	if path == "" {
		return nil
	}
	if len(args) > 0 && args[0] == "--refresh" {
		return refreshPrompt(path)
	}
	st, err := os.Stat(path)
	if b, rerr := os.ReadFile(path); rerr == nil {
		fmt.Print(strings.TrimSpace(string(b)))
	}
	if err != nil || time.Since(st.ModTime()) > promptTTL {
		// Touch first so concurrent prompts do not spawn many refreshers.
		os.MkdirAll(filepath.Dir(path), 0o700)
		if err != nil {
			os.WriteFile(path, nil, 0o600)
		} else {
			os.Chtimes(path, time.Now(), time.Now())
		}
		if exe, err := os.Executable(); err == nil {
			cmd := exec.Command(exe, "prompt", "--refresh")
			cmd.Stdout, cmd.Stderr, cmd.Stdin = nil, nil, nil
			if cmd.Start() == nil {
				cmd.Process.Release()
			}
		}
	}
	return nil
}

func refreshPrompt(path string) error {
	cfg, err := client.LoadConfig()
	if err != nil || cfg.Token == "" {
		return os.WriteFile(path, nil, 0o600)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c := client.New(cfg.Server, cfg.Token)
	n, err := c.Nest(ctx)
	if err != nil {
		return nil // keep the stale value
	}
	p, err := c.Profile(ctx)
	if err != nil {
		return nil
	}
	worst := game.MoodRavi
	rank := map[game.Mood]int{game.MoodRavi: 0, game.MoodContent: 1, game.MoodTriste: 2, game.MoodBoude: 3}
	hungry := false
	for _, k := range n.Kouaks {
		if m := game.Mood(k.Mood); rank[m] > rank[worst] {
			worst = m
		}
		if k.Hunger < 30 {
			hungry = true
		}
	}
	out := faceOf(worst)
	if hungry {
		out += " miam?"
	}
	if p.NextDaily.IsZero() || time.Now().After(p.NextDaily) {
		out += " !"
	}
	return os.WriteFile(path, []byte(out), 0o600)
}
