package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

const (
	helpNoteKeys        = "a–g natural · shift+letter sharp"
	helpFlatKeys        = "a–g natural · shift+letter sharp (Bb = shift+a)"
	helpFindKeys        = "←/→ move · 0–9 fret · shift+1…0 frets 10–19 · enter confirm"
	helpIntervalKeys    = "2–8 major/perfect · shift+2/3/6/7 minor · t tritone"
	danishShiftedDigits = `=!"#¤%&/()`
)

const (
	orderRandom = iota
	orderShuffled
	orderSequential
)

var orderNames = []string{"random", "pseudo random · each once before any repeats", "sequential"}

var fretKeys = func() map[string]int {
	keys := map[string]int{}
	for digit, symbol := range []rune(danishShiftedDigits) {
		shifted := 10 + (digit+9)%10
		keys[strconv.Itoa(digit)] = digit
		keys["shift+"+strconv.Itoa(digit)] = shifted
		keys[string(symbol)] = shifted
	}
	return keys
}()

type settings struct {
	enabled [6]bool
	lo, hi  int
	names   bool
	numbers bool
	inOrder bool
	order   int
}

func (s settings) positions() []pos {
	var ps []pos
	for str := len(s.enabled) - 1; str >= 0; str-- {
		for f := s.lo; s.enabled[str] && f <= s.hi; f++ {
			ps = append(ps, pos{str, f})
		}
	}
	return ps
}

func (s settings) board(marks map[pos]string) string {
	b := fretboard(max(s.hi, 12), marks, s.names, s.numbers)
	b = strings.ReplaceAll(b, "●", markerStyle.Render("●"))
	return strings.ReplaceAll(b, "○", rootStyle.Render("○"))
}

type game interface {
	next(s settings) bool
	view(s settings) string
	key(k string, s settings) (answered, correct bool, feedback string)
}

var games = []struct {
	name, desc, help string
	fretboard        bool
	stringOrder      bool
	game             game
}{
	{"Name the note", "name the marked note", helpNoteKeys, true, false, &nameNote{}},
	{"Find the note", "move the marker to the note asked for", helpFindKeys, true, true, &findNote{}},
	{"Name the interval", "name the distance between two marked notes", helpIntervalKeys, true, false, &nameInterval{}},
	{"Barre chords", "name each note of a barre chord, low string to high", helpNoteKeys, true, false, &barreChord{}},
	{"Chord tones", "name the 3rd, 5th or 7th of a chord", helpFlatKeys, false, false, &chordTone{}},
	{"Chords in a key", "name the chord on a degree of a major key", helpFlatKeys, false, false, &keyChord{}},
}

func pick[T comparable](options []T, prev T) T {
	for {
		o := options[rand.IntN(len(options))]
		if o != prev || len(options) == 1 {
			return o
		}
	}
}

type deck[T comparable] struct {
	queue    []T
	last     T
	settings settings
}

func (d *deck[T]) draw(options []T, s settings) T {
	if s != d.settings {
		d.queue, d.settings = nil, s
	}
	if s.order == orderRandom {
		d.last = pick(options, d.last)
		return d.last
	}
	if len(d.queue) == 0 {
		d.queue = slices.Clone(options)
		if s.order == orderShuffled {
			rand.Shuffle(len(d.queue), func(i, j int) { d.queue[i], d.queue[j] = d.queue[j], d.queue[i] })
			if end := len(d.queue) - 1; d.queue[0] == d.last {
				d.queue[0], d.queue[end] = d.queue[end], d.queue[0]
			}
		}
	}
	d.last, d.queue = d.queue[0], d.queue[1:]
	return d.last
}

type nameNote struct {
	at   pos
	deck deck[pos]
}

func (g *nameNote) next(s settings) bool {
	ps := s.positions()
	if len(ps) == 0 {
		return false
	}
	g.at = g.deck.draw(ps, s)
	return true
}

func (g *nameNote) view(s settings) string {
	return s.board(map[pos]string{g.at: "●"}) + "\n\nWhich note?"
}

func (g *nameNote) key(k string, _ settings) (bool, bool, string) {
	guess, ok := noteFromKey(k)
	if !ok {
		return false, false, ""
	}
	answer := noteAt(g.at.str, g.at.fret)
	if notes[guess] == answer {
		return true, true, answer
	}
	return true, false, fmt.Sprintf("%s — string %d, fret %d was %s", notes[guess], g.at.str+1, g.at.fret, answer)
}

type findNote struct {
	target    pos
	cursor    int
	queue     []pos
	settings  settings
	positions deck[pos]
	notes     deck[string]
}

func (g *findNote) next(s settings) bool {
	ps := s.positions()
	if len(ps) == 0 {
		return false
	}
	if s != g.settings {
		g.queue, g.settings = nil, s
	}
	if !s.inOrder {
		g.target = g.positions.draw(ps, s)
	} else {
		if len(g.queue) == 0 {
			g.queue = stringSweep(ps, g.notes.draw(noteNames(ps), s))
		}
		g.target, g.queue = g.queue[0], g.queue[1:]
	}
	g.cursor = min(max(g.cursor, s.lo), s.hi)
	return true
}

func noteNames(ps []pos) []string {
	var names []string
	for _, p := range ps {
		if n := noteAt(p.str, p.fret); !slices.Contains(names, n) {
			names = append(names, n)
		}
	}
	return names
}

func stringSweep(ps []pos, note string) []pos {
	var sweep []pos
	for _, p := range ps {
		visited := len(sweep) > 0 && sweep[len(sweep)-1].str == p.str
		if noteAt(p.str, p.fret) == note && !visited {
			sweep = append(sweep, p)
		}
	}
	return sweep
}

func (g *findNote) view(s settings) string {
	board := s.board(map[pos]string{{g.target.str, g.cursor}: "●"})
	return fmt.Sprintf("%s\n\nFind %s on this string", board, noteAt(g.target.str, g.target.fret))
}

func (g *findNote) key(k string, s settings) (bool, bool, string) {
	switch k {
	case "left", "h":
		g.cursor = max(g.cursor-1, s.lo)
	case "right", "l":
		g.cursor = min(g.cursor+1, s.hi)
	case "enter":
		want := noteAt(g.target.str, g.target.fret)
		got := noteAt(g.target.str, g.cursor)
		if got == want {
			return true, true, fmt.Sprintf("%s at fret %d", want, g.cursor)
		}
		return true, false, fmt.Sprintf("fret %d is %s — %s is at fret %d", g.cursor, got, want, g.target.fret)
	default:
		if fret, ok := fretKeys[k]; ok && fret >= s.lo && fret <= s.hi {
			g.cursor = fret
		}
	}
	return false, false, ""
}

type nameInterval struct {
	pair [2]pos
	deck deck[[2]pos]
}

func (g *nameInterval) next(s settings) bool {
	ps := s.positions()
	var pairs [][2]pos
	for _, root := range ps {
		for _, top := range ps {
			semis := pitch(top) - pitch(root)
			reach := max(top.fret-root.fret, root.fret-top.fret)
			if semis >= 1 && semis <= 12 && (root.str == top.str || reach <= 4) {
				pairs = append(pairs, [2]pos{root, top})
			}
		}
	}
	if len(pairs) == 0 {
		return false
	}
	g.pair = g.deck.draw(pairs, s)
	return true
}

func (g *nameInterval) view(s settings) string {
	board := s.board(map[pos]string{g.pair[0]: "○", g.pair[1]: "●"})
	return board + "\n\nWhich interval from ○ up to ●?"
}

func (g *nameInterval) key(k string, _ settings) (bool, bool, string) {
	guess, ok := intervalKeys[k]
	if !ok {
		return false, false, ""
	}
	root, top := g.pair[0], g.pair[1]
	answer := pitch(top) - pitch(root)
	if guess == answer {
		return true, true, intervalNames[answer]
	}
	unit := "semitones"
	if answer == 1 {
		unit = "semitone"
	}
	return true, false, fmt.Sprintf("%s — that was %s, %d %s (string %d fret %d → string %d fret %d)", intervalNames[guess], intervalNames[answer], answer, unit, root.str+1, root.fret, top.str+1, top.fret)
}

type barreChord struct {
	nameNote
	chord    barre
	queue    []pos
	settings settings
	chords   deck[barre]
}

func (s settings) plucked(c barre) []pos {
	return slices.DeleteFunc(c.notes(), func(p pos) bool { return !s.enabled[p.str] })
}

func (g *barreChord) next(s settings) bool {
	if s != g.settings {
		g.queue, g.settings = nil, s
	}
	if len(g.queue) == 0 {
		var chords []barre
		for shape := range barreShapes {
			for fret := max(s.lo, 1); fret <= s.hi-barreReach; fret++ {
				chord := barre{shape, fret}
				if len(s.plucked(chord)) > 0 {
					chords = append(chords, chord)
				}
			}
		}
		if len(chords) == 0 {
			return false
		}
		g.chord = g.chords.draw(chords, s)
		g.queue = s.plucked(g.chord)
	}
	g.at, g.queue = g.queue[0], g.queue[1:]
	return true
}

func (g *barreChord) view(s settings) string {
	marks := map[pos]string{}
	for _, p := range g.chord.notes() {
		marks[p] = "○"
	}
	marks[g.at] = "●"
	return fmt.Sprintf("%s\n\nChord: %s\n\nWhich note is ●?", s.board(marks), g.chord.name())
}

type chordQuestion struct {
	root      string
	typ, tone int
}

var chordQuestions = func() []chordQuestion {
	var qs []chordQuestion
	for _, root := range chordRoots {
		for typ, c := range chordTypes {
			spelling := strings.Join(chordSpelling(root, typ), " ")
			if strings.Contains(spelling, "##") || strings.Contains(spelling, "bb") {
				continue
			}
			for tone := range c.tones {
				qs = append(qs, chordQuestion{root, typ, tone})
			}
		}
	}
	return qs
}()

type chordTone struct {
	q    chordQuestion
	deck deck[chordQuestion]
}

func (g *chordTone) next(s settings) bool {
	g.q = g.deck.draw(chordQuestions, s)
	return true
}

func (g *chordTone) view(settings) string {
	c := chordTypes[g.q.typ]
	return fmt.Sprintf("Chord: %s %s (%s%s)\n\nWhich note is the %s?", g.q.root, c.name, g.q.root, c.symbol, toneNames[g.q.tone])
}

func (g *chordTone) key(k string, _ settings) (bool, bool, string) {
	guess, ok := noteFromKey(k)
	if !ok {
		return false, false, ""
	}
	chord := g.q.root + chordTypes[g.q.typ].symbol
	spelling := chordSpelling(g.q.root, g.q.typ)
	answer := spelling[g.q.tone+1]
	if guess == pitchClass(answer) {
		return true, true, fmt.Sprintf("%s = %s", chord, strings.Join(spelling, " "))
	}
	return true, false, fmt.Sprintf("%s — the %s of %s is %s (%s)", notes[guess], toneNames[g.q.tone], chord, answer, strings.Join(spelling, " "))
}

type keyQuestion struct {
	key    string
	degree int
}

var keyQuestions = func() []keyQuestion {
	var qs []keyQuestion
	for _, key := range majorKeys {
		for degree := 1; degree < len(majorScale); degree++ {
			qs = append(qs, keyQuestion{key, degree})
		}
	}
	return qs
}()

type keyChord struct {
	q    keyQuestion
	deck deck[keyQuestion]
}

func (g *keyChord) next(s settings) bool {
	g.q = g.deck.draw(keyQuestions, s)
	return true
}

func (g *keyChord) view(settings) string {
	return fmt.Sprintf("Key of %s major\n\nWhich chord is %s?  (press its root note)", g.q.key, numerals[g.q.degree])
}

func (g *keyChord) key(k string, _ settings) (bool, bool, string) {
	guess, ok := noteFromKey(k)
	if !ok {
		return false, false, ""
	}
	chords := keyChords(g.q.key)
	numeral, chord := numerals[g.q.degree], chords[g.q.degree]
	if guess == pitchClass(spell(g.q.key, g.q.degree, majorScale[g.q.degree])) {
		return true, true, fmt.Sprintf("%s in %s major = %s", numeral, g.q.key, chord)
	}
	return true, false, fmt.Sprintf("%s — %s in %s major is %s (%s)", notes[guess], numeral, g.q.key, chord, strings.Join(chords, " "))
}
