package game

import "strings"

// ArtWidth is the width of a rendered kouak, padding included.
const ArtWidth = 12

// ArtHeight is the number of lines of a rendered kouak.
const ArtHeight = 5

// ArtOptions tweak how a kouak is drawn.
type ArtOptions struct {
	Frame int  // animation frame counter
	Mood  Mood // "" for no mood (e.g. Kouakdex)
	Level int
	Still bool // no waddle (on water the kouak glides)
}

// Art returns the ASCII lines of a kouak, without colors.
// Lines are padded to ArtWidth so kouaks can be laid out side by side.
//
//	    www
//	    __
//	___( o)>
//	\ <_. )
//	 `---'
func Art(s *Species, o ArtOptions) []string {
	eye := s.Eye
	switch o.Mood {
	case MoodRavi:
		eye = '^'
	case MoodTriste:
		eye = 'T'
	case MoodBoude:
		eye = '`'
	}
	// Blink for one frame out of 20.
	if o.Frame%20 == 7 {
		eye = '-'
	}
	hat := s.Hat
	if HasEffect(o.Level, "couronne") {
		hat = "   www"
	}
	beak := ">"
	if o.Mood == MoodBoude {
		beak = "="
	}
	lines := []string{
		hat,
		"    __",
		"___( " + string(eye) + ")" + beak,
		"\\ <_. )",
		" `---'",
	}
	// Waddle: shift by one column every other half second, unless sulking.
	shift := ""
	if !o.Still && o.Mood != MoodBoude && (o.Frame/4)%2 == 1 {
		shift = " "
	}
	for i, l := range lines {
		lines[i] = pad(shift+l, ArtWidth)
	}
	return lines
}

// Silhouette is drawn for species not yet discovered.
func Silhouette() []string {
	lines := []string{"", "    ??", "???( ?)?", "? ???? )", " `---'"}
	for i, l := range lines {
		lines[i] = pad(l, ArtWidth)
	}
	return lines
}

func pad(s string, w int) string {
	n := len([]rune(s))
	if n >= w {
		return string([]rune(s)[:w])
	}
	return s + strings.Repeat(" ", w-n)
}
