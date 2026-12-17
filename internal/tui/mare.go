package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/MaxEntz/kouak/internal/client"
	"github.com/MaxEntz/kouak/internal/game"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) updateMare(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "d", "enter":
		return m, m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
			r, err := c.Daily(ctx)
			text := fmt.Sprintf("Récompense du jour : +%d plumes (série de %s)", r.Gained, days(r.Streak))
			if r.Booster != "" {
				text += " + un booster offert !"
			}
			return doneMsg{text: text, unlocked: r.Unlocked}, err
		})
	}
	return m, nil
}

func (m Model) viewMare() string {
	p := m.profile
	if p == nil {
		return sMuted.Render("Chargement…")
	}
	daily := sGood.Render("Récompense quotidienne disponible !  ") + key("d", "récupérer")
	if wait := time.Until(p.NextDaily); !p.NextDaily.IsZero() && wait > 0 {
		daily = sMuted.Render("Prochaine récompense dans " + humanDuration(wait))
	}
	streakInfo := sMuted.Render(fmt.Sprintf("Série : %s. Un booster offert tous les %d jours.", days(p.Streak), game.DailyBoosterEvery))

	var feed []string
	feed = append(feed, sTitle.Render("Fil de la mare"))
	maxFeed := max(5, m.h-12)
	for i, e := range m.events {
		if i >= maxFeed {
			break
		}
		msg := truncate(e.Message, 70)
		switch e.Kind {
		case "pull":
			msg = sWarn.Render(msg)
		case "duel":
			msg = sText.Render(msg)
		case "join":
			msg = sGood.Render(msg)
		case "level", "achievement":
			msg = sTitle.Render(msg)
		}
		feed = append(feed, sMuted.Render(fmt.Sprintf("%-14s", ago(e.At)))+msg)
	}

	done := map[string]bool{}
	for _, id := range p.Achievements {
		done[id] = true
	}
	var ach []string
	ach = append(ach, sTitle.Render(fmt.Sprintf("Succès %d/%d", len(p.Achievements), len(game.Achievements))))
	for _, a := range game.Achievements {
		cur := min(p.Stats[a.Stat], a.Goal)
		if done[a.ID] {
			ach = append(ach, sGood.Render("● "+a.Name)+sMuted.Render(fmt.Sprintf(" +%d", a.Reward)))
		} else if a.Stat == game.StatMaxRarity {
			ach = append(ach, sMuted.Render(fmt.Sprintf("○ %s — %s", a.Name, a.Desc)))
		} else {
			ach = append(ach, sMuted.Render(fmt.Sprintf("○ %s — %s (%d/%d)", a.Name, a.Desc, cur, a.Goal)))
		}
	}
	left := strings.Join(append([]string{daily, streakInfo, ""}, feed...), "\n")
	return columns(4, left, strings.Join(ach, "\n"))
}
