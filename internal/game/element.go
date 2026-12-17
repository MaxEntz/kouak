package game

// Element drives duel type advantages.
type Element string

const (
	Water   Element = "eau"
	Fire    Element = "feu"
	Plant   Element = "plante"
	Thunder Element = "foudre"
	Shadow  Element = "ombre"
	Cosmos  Element = "cosmos"
)

// beats[a] lists the elements a has the advantage against.
var beats = map[Element][]Element{
	Water:   {Fire},
	Fire:    {Plant},
	Plant:   {Water, Thunder},
	Thunder: {Water},
	Shadow:  {Cosmos},
	Cosmos:  {Shadow},
}

// TypeAdvantage is the duel multiplier applied when attacker beats defender.
const TypeAdvantage = 1.3

// Multiplier returns TypeAdvantage if a beats b, else 1.
func (a Element) Multiplier(b Element) float64 {
	for _, e := range beats[a] {
		if e == b {
			return TypeAdvantage
		}
	}
	return 1
}

// Icon is a short label for the TUI.
func (a Element) Icon() string {
	switch a {
	case Water:
		return "~ Eau"
	case Fire:
		return "* Feu"
	case Plant:
		return "& Plante"
	case Thunder:
		return "! Foudre"
	case Shadow:
		return "# Ombre"
	case Cosmos:
		return "+ Cosmos"
	}
	return string(a)
}
