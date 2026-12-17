package tui

import (
	"context"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"sort"
	"strings"
	"time"

	"github.com/MaxEntz/kouak/internal/api"
	"github.com/MaxEntz/kouak/internal/client"
	"github.com/MaxEntz/kouak/internal/game"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// The nest is drawn as the pond itself. Every visual state carries data:
//   - how high a kouak floats   = its satiété (a hungry kouak sinks to the eyes)
//   - how it moves              = its humeur (ravi swims with a wake, triste
//     stays still, boude hides in the reeds with its back turned)
//   - ◆ floating next to it     = plumes waiting to be collected
//   - sky colors and sun/moon   = the real local hour

const (
	skyRows   = 3
	reedZone  = 9 // columns of reeds on the left, where sulking kouaks hide
	duckWidth = 9 // visible width of the art (game.ArtWidth includes padding)
)

// duckState is the client-side position of a kouak on the pond.
type duckState struct {
	x, target float64
	dir       int // +1 right, -1 left
	rng       *rand.Rand
}

// pondAnim is a short animation played on top of the pond.
type pondAnim struct {
	kind    string // food id, "pet"
	species string
	start   int
}

const animFrames = 30

type collectAnim struct {
	start int
	from  [][2]int
}

// pocketState is the food selector shown while feeding.
type pocketState struct {
	sel int
}

func hashStr(s string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	return h.Sum64()
}

// band returns the horizontal range a nest slot swims in.
func band(slot, slots, w int) (float64, float64) {
	usable := float64(w - reedZone - 2)
	bw := usable / float64(max(slots, 1))
	lo := float64(reedZone+1) + bw*float64(slot)
	return lo, lo + bw - duckWidth
}

func (m *Model) duck(k api.Kouak, w int) *duckState {
	if m.ducks == nil {
		m.ducks = map[string]*duckState{}
	}
	d, ok := m.ducks[k.Species]
	if !ok {
		seed := hashStr(k.Species)
		d = &duckState{dir: 1, rng: rand.New(rand.NewPCG(seed, seed^0x9e37))}
		lo, hi := band(slotOf(k), m.nest.Slots, w)
		d.x = lo + d.rng.Float64()*math.Max(hi-lo, 1)
		d.target = d.x
		m.ducks[k.Species] = d
	}
	return d
}

func slotOf(k api.Kouak) int {
	if k.NestSlot == nil {
		return 0
	}
	return *k.NestSlot
}

// stepPond moves the kouaks one frame.
func (m *Model) stepPond() {
	if m.nest == nil || m.w == 0 {
		return
	}
	w := m.w
	for _, k := range m.nest.Kouaks {
		d := m.duck(k, w)
		mood := game.Mood(k.Mood)
		lo, hi := band(slotOf(k), m.nest.Slots, w)
		speed := 0.0
		switch mood {
		case game.MoodRavi:
			speed = 0.55
		case game.MoodContent:
			speed = 0.2
		case game.MoodBoude:
			lo, hi = 1, 1 // into the reeds
			speed = 0.35
		}
		if mood == game.MoodBoude {
			d.target = 1
		} else if math.Abs(d.target-d.x) < 0.5 || d.target < lo || d.target > hi {
			if d.rng.IntN(12) == 0 || d.target < lo || d.target > hi {
				d.target = lo + d.rng.Float64()*math.Max(hi-lo, 0)
			}
		}
		// After a resize a kouak may sit outside its band: put it back.
		if mood != game.MoodBoude && (d.x < lo-1 || d.x > hi+1) {
			d.x = math.Max(lo, math.Min(hi, d.x))
			d.target = d.x
		}
		if speed > 0 {
			delta := d.target - d.x
			step := math.Copysign(math.Min(speed, math.Abs(delta)), delta)
			d.x += step
			if math.Abs(step) > 0.05 {
				d.dir = int(math.Copysign(1, step))
			}
		}
		if mood == game.MoodBoude {
			d.dir = -1 // back turned to the others
		}
	}
	// Plume counter rolls toward the real value.
	if m.profile != nil {
		target := float64(m.profile.Plumes)
		diff := target - m.plumeShown
		if math.Abs(diff) < 1 {
			m.plumeShown = target
		} else {
			m.plumeShown += math.Copysign(math.Max(1, math.Abs(diff)*0.18), diff)
		}
	}
	// Drop finished animations.
	keep := m.pondAnims[:0]
	for _, a := range m.pondAnims {
		if m.frame-a.start < animFrames+10 {
			keep = append(keep, a)
		}
	}
	m.pondAnims = keep
	if m.collecting != nil && m.frame-m.collecting.start > 12 {
		m.collecting = nil
	}
}

// waterlines returns the row of the water surface for each lane.
func waterlines(h int) []int {
	if h >= skyRows+9+4 {
		return []int{skyRows + 4, skyRows + 10}
	}
	return []int{skyRows + 4}
}

// floatLine is the art line sitting at the water surface: the lower it is,
// the higher the kouak floats.
func floatLine(hunger float64) int {
	switch {
	case hunger >= 70:
		return 4
	case hunger >= 30:
		return 3
	}
	return 2
}

func (m Model) viewPond() string {
	if m.nest == nil {
		return sMuted.Render("\n  La mare se remplit…")
	}
	p := m.pal()
	now := time.Now()
	hour := now.Hour()
	if m.forceHour >= 0 {
		hour = m.forceHour
	}
	infoH := 4
	h := max(skyRows+8, min(m.h-6-infoH, 22))
	w := max(m.w, 40)
	cv := newCanvas(w, h, p.water)
	cv.bg(0, 0, w, skyRows, p.sky)
	cv.bg(0, skyRows, w, skyRows+3, p.deep)

	// Sun or moon, placed by the real hour, and its glint on the water.
	pos := skyPos(now, hour)
	lx := int(float64(reedZone+4) + pos*float64(w-reedZone-10))
	ly := int(math.Round(2 - 2*math.Sin(math.Pi*math.Max(0, math.Min(1, pos)))))
	if p.isNight {
		for i := 0; i < w/6; i++ {
			sx := int(hashStr(fmt.Sprint("star", i)) % uint64(w))
			sy := int(hashStr(fmt.Sprint("sy", i)) % skyRows)
			if (m.frame/7+i)%9 != 0 {
				cv.set(sx, sy, '·', p.faint, false)
			}
		}
	}
	cv.set(lx, ly, '●', p.light, true)
	for y := skyRows; y < min(h, skyRows+7); y++ {
		if (y+m.frame/3)%2 == 0 {
			off := int(hashStr(fmt.Sprint(y, m.frame/5)) % 3)
			cv.text(lx-1+off-1, y, "─", p.glint, false)
		}
	}

	// Drifting ripples.
	for i := 0; i < w*h/40; i++ {
		x := int((hashStr(fmt.Sprint("rx", i)) + uint64(m.frame/6)) % uint64(w))
		y := skyRows + int(hashStr(fmt.Sprint("ry", i))%uint64(max(h-skyRows, 1)))
		cv.set(x, y, '~', p.ripple, false)
	}

	lanes := waterlines(h)
	slots := m.nestSlots()
	selected := m.selectedNestKouak()

	// Empty slots: a faint mark on the water.
	for i, k := range slots {
		if k != nil {
			continue
		}
		lo, hi := band(i, len(slots), w)
		wl := lanes[i%len(lanes)]
		label := "place libre"
		if i == m.nestSel {
			label = "▸ place libre · a"
		}
		cv.text(int((lo+hi)/2), wl, label, p.faint, i == m.nestSel)
	}

	// Kouaks, back lane first so the front lane overlaps it.
	order := append([]api.Kouak(nil), m.nest.Kouaks...)
	sort.SliceStable(order, func(i, j int) bool { return slotOf(order[i])%len(lanes) < slotOf(order[j])%len(lanes) })
	var feathers [][2]int
	for _, k := range order {
		d := m.ducks[k.Species]
		if d == nil {
			continue
		}
		wl := lanes[slotOf(k)%len(lanes)]
		fx := m.drawDuck(cv, p, k, d, wl, selected != nil && selected.Species == k.Species)
		feathers = append(feathers, fx...)
	}

	// Reeds in front of whoever hides there.
	for i, x := range []int{1, 2, 4, 5, 7} {
		top := skyRows - 2 + i%2
		sway := (m.frame/8 + i) % 3
		for y := top; y < h; y++ {
			r := '|'
			if y == top {
				r = []rune{'\\', '|', '/'}[sway]
			}
			cv.set(x, y, r, p.reed, false)
		}
	}

	// Collected plumes fly to the counter (top-left).
	if c := m.collecting; c != nil {
		t := float64(m.frame-c.start) / 12
		for _, f := range c.from {
			x := int(float64(f[0]) * (1 - t))
			y := int(float64(f[1]) * (1 - t))
			cv.set(x, y, '◆', p.light, true)
		}
	}

	return cv.String() + "\n" + m.pondInfo(p, feathers)
}

// drawDuck draws one kouak with its float level, wake, plumes and
// animations, and returns the positions of its floating plumes.
func (m Model) drawDuck(cv *canvas, p hourPalette, k api.Kouak, d *duckState, wl int, selected bool) [][2]int {
	sp := species(k.Species)
	mood := game.Mood(k.Mood)
	fl := floatLine(k.Hunger)
	top := wl - fl
	x := int(math.Round(d.x))

	// Animation tweaks: head dips while eating.
	eating := false
	for _, a := range m.pondAnims {
		e := m.frame - a.start
		if a.species == k.Species && a.kind != "pet" && e > 8 && e < 22 {
			eating = true
		}
	}
	lines := game.Art(sp, game.ArtOptions{Frame: m.frame + int(hashStr(k.Species)%20), Mood: mood, Level: k.Level, Still: true})
	if eating && (m.frame/2)%2 == 0 {
		lines[2] = strings.Replace(lines[2], ")>", ")=", 1)
	}
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	if d.dir < 0 {
		lines = mirror(lines)
	}

	color := lipgloss.Color(sp.Color)
	if k.Shiny {
		color = lipgloss.Color(rainbow[(m.frame/2)%len(rainbow)])
	}
	aura := game.HasEffect(k.Level, "aura")
	for i, l := range lines {
		c, bold := color, aura
		if i == 0 && game.HasEffect(k.Level, "couronne") {
			c, bold = "#FFD700", true
		}
		row := top + i
		if i > fl+1 { // deep under water: not visible
			continue
		}
		switch {
		case i > fl: // under water: drawn faint, like seen through the surface
			c, bold = p.ripple, false
		case i == fl && fl == 2: // starving: only the head stays out
			under, head := splitHead(l, d.dir)
			cv.sprite(x, row, []string{under}, p.ripple, false)
			cv.sprite(x, row, []string{head}, c, bold)
			continue
		}
		cv.sprite(x, row, []string{l}, c, bold)
	}

	// Surface line around the body.
	cv.set(x-1, wl, '~', p.glint, false)
	cv.set(x+duckWidth, wl, '~', p.glint, false)

	// Wake behind a swimming kouak.
	if mood == game.MoodRavi && math.Abs(d.target-d.x) > 0.5 {
		wake := []rune("=~-·")
		for i, r := range wake {
			wx := x - 2 - i
			if d.dir < 0 {
				wx = x + duckWidth + 1 + i
			}
			if (m.frame+i)%4 != 0 {
				cv.set(wx, wl, r, p.glint, false)
			}
		}
	}

	// Bubbles (level 3+), shiny sparkle.
	if game.HasEffect(k.Level, "bulles") && (mood == game.MoodRavi || mood == game.MoodContent) {
		bx := x + 7 + (m.frame/3)%2
		by := top - 1 - (m.frame/2)%3
		cv.set(bx, by, []rune("°o")[(m.frame/5)%2], p.glint, false)
	}
	if k.Shiny {
		cv.set(x+(m.frame/2)%duckWidth, top-1, '✦', "#FFD700", true)
	}
	// Cri (level 7+) every ~15s.
	if game.HasEffect(k.Level, "cri") && (m.frame+int(hashStr(k.Species)%100))%100 < 14 {
		cv.text(x, top-2, "« "+truncate(sp.Cry, 18)+" »", p.ink, true)
	}

	// Name under the kouak, selection marker above.
	name := truncate(kouakName(k), 14)
	nameColor := p.faint
	if selected {
		nameColor = p.ink
		cv.set(x+4, top-1, '▼', p.light, true)
	}
	cv.text(x, wl+2, name, nameColor, selected)

	// Plumes waiting: ◆ floating beside it.
	var feathers [][2]int
	if m.collecting == nil {
		n := min(5, int(k.Pending/5))
		if k.Pending >= 1 {
			n = max(n, 1)
		}
		for i := 0; i < n; i++ {
			fx := x + duckWidth + 2 + i*2
			if d.dir < 0 {
				fx = x - 3 - i*2
			}
			r := '◆'
			if (m.frame/4+i)%3 == 0 {
				r = '◇'
			}
			cv.set(fx, wl+1, r, p.light, false)
			feathers = append(feathers, [2]int{fx, wl + 1})
		}
	}

	m.drawAnims(cv, p, k, x, top, wl, d.dir)
	return feathers
}

// splitHead separates the head "( o)>" from the body on the eye line, so a
// starving kouak shows only its head above the water.
func splitHead(l string, dir int) (under, head string) {
	r := []rune(l)
	u := []rune(strings.Repeat(" ", len(r)))
	hd := []rune(strings.Repeat(" ", len(r)))
	for i, c := range r {
		inHead := i >= len(r)-5
		if dir < 0 {
			inHead = i < 5
		}
		if inHead {
			hd[i] = c
		} else {
			u[i] = c
		}
	}
	return string(u), string(hd)
}

// drawAnims draws feeding and petting animations around a kouak.
func (m Model) drawAnims(cv *canvas, p hourPalette, k api.Kouak, x, top, wl, dir int) {
	beak := x + duckWidth
	if dir < 0 {
		beak = x - 4
	}
	for _, a := range m.pondAnims {
		if a.species != k.Species {
			continue
		}
		e := m.frame - a.start
		switch a.kind {
		case "graines":
			if e < 8 { // a handful falls
				for i := 0; i < 5; i++ {
					cv.set(beak+i-1, wl-7+e+(i%2), '·', "#E8D28A", false)
				}
			} else if e < 22 {
				left := 5 - (e-8)/3
				for i := 0; i < left; i++ {
					cv.set(beak+i-1, wl, []rune(".:·")[i%3], "#E8D28A", true)
				}
			}
		case "pain":
			if e < 7 {
				cv.text(beak, wl-6+e, "▄▄", "#D9A45B", true)
			} else if e < 14 {
				cv.text(beak, wl, strings.Repeat("▄", max(1, (14-e)*2/7)), "#D9A45B", true)
			} else if e < animFrames+8 { // tummy ache
				sw := []string{"@ ~", "~ @", " ~@"}[(e/3)%3]
				cv.text(x+3, top-1, sw, "#8FBF4A", true)
			}
		case "ver":
			if e < 20 {
				wig := []string{"~s~", "s~s"}[(e/2)%2]
				if e > 14 {
					wig = wig[:max(1, 3-(e-14)/2)]
				}
				cv.text(beak, wl, wig, "#D98C8C", true)
			}
		case "petitspois":
			if e < 20 {
				left := 3 - max(0, (e-10)/3)
				for i := 0; i < left; i++ {
					y := wl - (e+i)%2
					cv.set(beak+i*2, y, 'o', "#7CC243", true)
				}
			}
		case "salade":
			if e < 22 {
				leaf := "%%%"[:max(1, 3-e/7)]
				cv.text(beak, wl, leaf, "#9BD35A", true)
			}
		case "caviar":
			if e < 8 {
				cv.text(beak, wl-1, "[=]", "#C0C0C0", true)
			}
			if e >= 4 && e < animFrames {
				for i := 0; i < 6; i++ {
					ang := float64(i)/6*2*math.Pi + float64(e)/4
					sx := x + 4 + int(6*math.Cos(ang))
					sy := top + 2 + int(2*math.Sin(ang))
					cv.set(sx, sy, []rune("✦·")[(e+i)%2], "#FFD700", true)
				}
			}
		case "pet": // rings spreading on the water
			if e < 14 {
				r := e / 2
				cv.set(x-1-r, wl, '(', p.glint, false)
				cv.set(x+duckWidth+r, wl, ')', p.glint, false)
				if e < 10 {
					cv.text(x+1, top-1, "♥ kouak", p.ink, true)
				}
			}
		}
	}
}

func (m Model) pondInfo(p hourPalette, _ [][2]int) string {
	ink := lipgloss.NewStyle().Foreground(p.ink)
	faint := lipgloss.NewStyle().Foreground(p.faint)
	light := lipgloss.NewStyle().Foreground(p.light).Bold(true)
	var l1, l2 string
	if m.pocket != nil {
		l1 = light.Render("Lancer quoi ?  ") + m.viewPocket(p)
		l2 = faint.Render("←→ choisir · entrée lancer · échap ranger")
		return l1 + "\n" + l2 + "\n"
	}
	if k := m.selectedNestKouak(); k != nil {
		sp := species(k.Species)
		mood := game.Mood(k.Mood)
		pet := "câlin prêt"
		if wait := time.Until(k.CanPetAt); wait > 0 {
			pet = "câlin dans " + humanDuration(wait)
		}
		shiny := ""
		if k.Shiny {
			shiny = light.Render(" ✦")
		}
		l1 = lipgloss.NewStyle().Foreground(lipgloss.Color(sp.Rarity.Color())).Bold(true).Render(kouakName(*k)) + shiny +
			faint.Render(fmt.Sprintf("  %s · %s · niv.%d", sp.Rarity, sp.Element.Icon(), k.Level)) + "   " +
			moodStyle(mood).Render(moodLine(mood))
		l2 = ink.Render(fmt.Sprintf("satiété %.0f · humeur %.0f · %.1f ◆/h · %d ◆ sur l'eau · %s",
			k.Hunger, k.Happiness, k.IncomeHour, int(k.Pending), pet))
	} else {
		l1 = faint.Render("Place libre. a pour y installer un kouak de ta réserve.")
	}
	keys := help(key("←→", "choisir"), key("f", "nourrir"), key("p", "câlin"),
		key("c", fmt.Sprintf("ramasser %d ◆", m.nest.Pending)), key("a", "installer"), key("r", "renommer"))
	return l1 + "\n" + l2 + "\n" + keys
}

func moodLine(m game.Mood) string {
	switch m {
	case game.MoodRavi:
		return "nage, ravi"
	case game.MoodContent:
		return "se laisse flotter"
	case game.MoodTriste:
		return "triste, ne bouge plus (production ÷2)"
	}
	return "boude dans les roseaux, ne produit rien"
}

func (m Model) viewPocket(p hourPalette) string {
	inv := map[string]int{}
	if m.profile != nil {
		inv = m.profile.Inventory
	}
	short := map[string]string{"ver": "Ver", "petitspois": "Pois", "caviar": "Caviar"}
	compact := m.w < 115
	var parts []string
	for i, f := range game.Foods {
		label := f.Name
		if n, ok := short[f.ID]; ok && compact {
			label = n
		}
		if n := inv[f.ID]; n > 0 {
			label += fmt.Sprintf(" ×%d", n)
		} else {
			label += fmt.Sprintf(" %d◆", f.Price)
		}
		st := lipgloss.NewStyle().Foreground(p.faint)
		if i == m.pocket.sel {
			st = lipgloss.NewStyle().Foreground(lipgloss.Color("#000000")).Background(p.light).Bold(true)
			label = " " + label + " "
		}
		parts = append(parts, st.Render(label))
	}
	return strings.Join(parts, "  ")
}

func (m Model) updatePond(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.pocket != nil {
		return m.updatePocket(msg)
	}
	slots := m.nestSlots()
	k := m.selectedNestKouak()
	switch msg.String() {
	case "left", "h":
		m.nestSel = max(0, m.nestSel-1)
	case "right", "l":
		m.nestSel = min(max(len(slots)-1, 0), m.nestSel+1)
	case "c":
		if m.nest.Pending == 0 {
			m.say("Rien ne flotte sur l'eau pour l'instant.", false)
			return m, nil
		}
		m.collecting = &collectAnim{start: m.frame, from: m.lastFeathers()}
		return m, m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
			r, err := c.Collect(ctx)
			return doneMsg{text: fmt.Sprintf("+%d plumes ramassées sur l'eau", r.Collected)}, err
		})
	case "f":
		if k == nil {
			return m, nil
		}
		if k.Hunger >= game.FullThreshold {
			m.say(kouakName(*k)+" n'a plus faim.", false)
			return m, nil
		}
		m.pocket = &pocketState{sel: 1}
	case "p":
		if k == nil {
			return m, nil
		}
		if time.Until(k.CanPetAt) > 0 {
			m.say(kouakName(*k)+" veut un peu d'espace.", true)
			return m, nil
		}
		m.pondAnims = append(m.pondAnims, pondAnim{kind: "pet", species: k.Species, start: m.frame})
		sp := k.Species
		return m, m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
			r, err := c.Pet(ctx, sp)
			return doneMsg{text: r.Message, unlocked: r.Unlocked}, err
		})
	case "a", "enter":
		m.picker = m.assignPicker(m.nestSel)
	case "r":
		if k == nil {
			return m, nil
		}
		m.renaming = true
		m.renameSp = k.Species
		m.rename.SetValue(k.Nickname)
		m.rename.Focus()
	}
	return m, nil
}

func (m Model) updatePocket(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "f", "q":
		m.pocket = nil
	case "left", "h":
		m.pocket.sel = (m.pocket.sel + len(game.Foods) - 1) % len(game.Foods)
	case "right", "l":
		m.pocket.sel = (m.pocket.sel + 1) % len(game.Foods)
	case "enter", " ":
		k := m.selectedNestKouak()
		food := game.Foods[m.pocket.sel]
		m.pocket = nil
		if k == nil {
			return m, nil
		}
		m.pondAnims = append(m.pondAnims, pondAnim{kind: food.ID, species: k.Species, start: m.frame})
		sp := k.Species
		return m, m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
			r, err := c.Feed(ctx, sp, food.ID)
			return doneMsg{text: r.Message, unlocked: r.Unlocked}, err
		})
	}
	return m, nil
}

// lastFeathers recomputes where plumes float, to start the collect flight.
func (m Model) lastFeathers() [][2]int {
	if m.nest == nil {
		return nil
	}
	h := max(skyRows+8, min(m.h-6-4, 22))
	lanes := waterlines(h)
	var out [][2]int
	for _, k := range m.nest.Kouaks {
		d := m.ducks[k.Species]
		if d == nil || k.Pending < 1 {
			continue
		}
		wl := lanes[slotOf(k)%len(lanes)]
		n := max(1, min(5, int(k.Pending/5)))
		for i := 0; i < n; i++ {
			fx := int(d.x) + duckWidth + 2 + i*2
			if d.dir < 0 {
				fx = int(d.x) - 3 - i*2
			}
			out = append(out, [2]int{fx, wl + 1})
		}
	}
	return out
}

// nestSlots returns the kouak of each slot (nil when empty).
func (m Model) nestSlots() []*api.Kouak {
	if m.nest == nil {
		return nil
	}
	slots := make([]*api.Kouak, m.nest.Slots)
	for i := range m.nest.Kouaks {
		k := &m.nest.Kouaks[i]
		if k.NestSlot != nil && *k.NestSlot < len(slots) {
			slots[*k.NestSlot] = k
		}
	}
	return slots
}

func (m Model) selectedNestKouak() *api.Kouak {
	slots := m.nestSlots()
	if m.nestSel < len(slots) {
		return slots[m.nestSel]
	}
	return nil
}

func (m Model) assignPicker(slot int) *picker {
	p := &picker{title: fmt.Sprintf("Qui va nager à la place %d ?", slot+1)}
	ks := append([]api.Kouak(nil), m.collection...)
	sort.SliceStable(ks, func(i, j int) bool {
		a, b := species(ks[i].Species), species(ks[j].Species)
		if a.Rarity != b.Rarity {
			return a.Rarity > b.Rarity
		}
		return ks[i].Level > ks[j].Level
	})
	p.items = append(p.items, pickItem{label: sMuted.Render("(laisser la place libre)"), value: ""})
	for _, k := range ks {
		sp := species(k.Species)
		where := sMuted.Render("dort en réserve")
		if k.NestSlot != nil {
			where = sWarn.Render(fmt.Sprintf("nage à la place %d", *k.NestSlot+1))
		}
		shiny := ""
		if k.Shiny {
			shiny = " ✦"
		}
		label := fmt.Sprintf("%-20s %s niv.%-2d %s%s", truncate(kouakName(k), 20), stars(sp.Rarity), k.Level, where, shiny)
		p.items = append(p.items, pickItem{label: label, value: k.Species})
	}
	p.onChoose = func(m Model, it pickItem) (Model, tea.Cmd) {
		return m, m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
			_, err := c.Assign(ctx, slot, it.value)
			return doneMsg{text: "La mare est réorganisée."}, err
		})
	}
	return p
}
