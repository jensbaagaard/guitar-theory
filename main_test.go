package main

import (
	"slices"
	"strings"
	"testing"
)

func TestNoteAt(t *testing.T) {
	cases := []struct {
		name      string
		str, fret int
		want      string
	}{
		{"open low E", 5, 0, "E"},
		{"low E fret 3", 5, 3, "G"},
		{"A string fret 2", 4, 2, "B"},
		{"A string fret 11", 4, 11, "G#"},
		{"D string fret 4", 3, 4, "F#"},
		{"G string fret 4", 2, 4, "B"},
		{"B string fret 1", 1, 1, "C"},
		{"high e fret 1", 0, 1, "F"},
		{"low E fret 12", 5, 12, "E"},
		{"high e fret 24", 0, 24, "E"},
	}
	for _, c := range cases {
		if got := noteAt(c.str, c.fret); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

func TestSpell(t *testing.T) {
	cases := []struct {
		name         string
		root         string
		steps, semis int
		want         string
	}{
		{"major 3rd of A", "A", 2, 4, "C#"},
		{"minor 3rd of C", "C", 2, 3, "Eb"},
		{"4th of F", "F", 3, 5, "Bb"},
		{"major 7th of F#", "F#", 6, 11, "E#"},
		{"minor 3rd of Ab", "Ab", 2, 3, "Cb"},
	}
	for _, c := range cases {
		if got := spell(c.root, c.steps, c.semis); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

func TestKeyChords(t *testing.T) {
	got := strings.Join(keyChords("F"), " ")

	if want := "F Gm Am Bb C Dm Edim"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestStringNamesSetting(t *testing.T) {
	if !strings.Contains(fretboard(12, nil, true, true), "E  ║") {
		t.Error("string names missing when enabled")
	}
	if strings.ContainsAny(fretboard(12, nil, false, true), "eBGDAE") {
		t.Error("string names shown when disabled")
	}
}

func TestFretNumbersSetting(t *testing.T) {
	if !strings.Contains(fretboard(12, nil, true, true), "12") {
		t.Error("fret numbers missing when enabled")
	}
	if strings.ContainsAny(fretboard(12, nil, true, false), "0123456789") {
		t.Error("fret numbers shown when disabled")
	}
}

func TestQuestionsStayWithinSelection(t *testing.T) {
	s := settings{enabled: [6]bool{1: true, 4: true}, lo: 5, hi: 7}
	g := &nameNote{}

	for range 200 {
		g.next(s)
		if !s.enabled[g.at.str] || g.at.fret < 5 || g.at.fret > 7 {
			t.Fatalf("got string %d fret %d, outside strings 2/5 frets 5-7", g.at.str+1, g.at.fret)
		}
	}
}

func TestNoQuestionWithoutStrings(t *testing.T) {
	g := &nameNote{}

	if g.next(settings{lo: 0, hi: 12}) {
		t.Error("got a question with no strings enabled")
	}
}

func TestNameNoteNaturalGuess(t *testing.T) {
	g := &nameNote{at: pos{5, 3}}

	answered, correct, _ := g.key("g", settings{})

	if !answered || !correct {
		t.Errorf("got answered=%v correct=%v, want both true", answered, correct)
	}
}

func TestNameNoteShiftedLetterGuessesSharp(t *testing.T) {
	g := &nameNote{at: pos{3, 4}}

	answered, correct, _ := g.key("F", settings{})

	if !answered || !correct {
		t.Errorf("got answered=%v correct=%v, want both true", answered, correct)
	}
}

func TestNameNoteWrongGuess(t *testing.T) {
	g := &nameNote{at: pos{5, 3}}

	answered, correct, _ := g.key("a", settings{})

	if !answered || correct {
		t.Errorf("got answered=%v correct=%v, want answered but wrong", answered, correct)
	}
}

func TestNameNoteIgnoresNonNoteKey(t *testing.T) {
	g := &nameNote{at: pos{5, 3}}

	answered, _, _ := g.key("B", settings{})

	if answered {
		t.Error("B# counted as an answer")
	}
}

func TestFindNoteAcceptsMarkerMovedOntoTheNote(t *testing.T) {
	s := settings{lo: 0, hi: 12}
	g := &findNote{target: pos{5, 3}, cursor: 2}

	g.key("right", s)
	answered, correct, _ := g.key("enter", s)

	if !answered || !correct {
		t.Errorf("got answered=%v correct=%v, want both true", answered, correct)
	}
}

func TestFindNoteAcceptsSameNoteAnOctaveUp(t *testing.T) {
	s := settings{lo: 0, hi: 12}
	g := &findNote{target: pos{5, 0}, cursor: 12}

	_, correct, _ := g.key("enter", s)

	if !correct {
		t.Error("fret 12 rejected for an open-string note")
	}
}

func TestFindNoteRejectsOtherFret(t *testing.T) {
	s := settings{lo: 0, hi: 12}
	g := &findNote{target: pos{5, 3}, cursor: 4}

	answered, correct, _ := g.key("enter", s)

	if !answered || correct {
		t.Errorf("got answered=%v correct=%v, want answered but wrong", answered, correct)
	}
}

func TestFindNoteMarkerStaysInFretRange(t *testing.T) {
	s := settings{lo: 3, hi: 5}
	g := &findNote{target: pos{5, 5}, cursor: 5}

	g.key("right", s)

	if g.cursor != 5 {
		t.Errorf("marker at fret %d, want 5", g.cursor)
	}
}

func TestFindNoteTypedFretMovesMarker(t *testing.T) {
	s := settings{lo: 0, hi: 12}
	g := &findNote{target: pos{5, 3}, cursor: 9}

	g.key("3", s)
	answered, correct, _ := g.key("enter", s)

	if !answered || !correct {
		t.Errorf("got answered=%v correct=%v, want both true", answered, correct)
	}
}

func TestFindNotePlainDigitsDoNotCombine(t *testing.T) {
	s := settings{lo: 0, hi: 12}
	g := &findNote{target: pos{5, 3}, cursor: 0}

	g.key("1", s)
	g.key("2", s)

	if g.cursor != 2 {
		t.Errorf("marker at fret %d, want 2", g.cursor)
	}
}

func TestFindNoteShiftedDigitsCountOnFromTen(t *testing.T) {
	cases := []struct {
		key  string
		want int
	}{
		{"!", 10},
		{`"`, 11},
		{"#", 12},
		{"¤", 13},
		{"%", 14},
		{"&", 15},
		{"/", 16},
		{"(", 17},
		{")", 18},
		{"=", 19},
		{"shift+1", 10},
		{"shift+0", 19},
	}
	for _, c := range cases {
		g := &findNote{target: pos{5, 3}, cursor: 0}

		g.key(c.key, settings{lo: 0, hi: 24})

		if g.cursor != c.want {
			t.Errorf("%s: marker at fret %d, want %d", c.key, g.cursor, c.want)
		}
	}
}

func TestFindNoteTypedFretOutsideRangeIsIgnored(t *testing.T) {
	s := settings{lo: 3, hi: 5}
	g := &findNote{target: pos{5, 5}, cursor: 4}

	g.key("9", s)

	if g.cursor != 4 {
		t.Errorf("marker at fret %d, want 4", g.cursor)
	}
}

func TestFindNoteInOrderAsksOneNoteOnEveryStringLowToHigh(t *testing.T) {
	s := settings{enabled: [6]bool{true, true, true, true, true, true}, lo: 0, hi: 12, inOrder: true}
	g := &findNote{}

	var strs []int
	asked := map[string]bool{}
	for range 6 {
		g.next(s)
		strs = append(strs, g.target.str)
		asked[noteAt(g.target.str, g.target.fret)] = true
	}

	if want := []int{5, 4, 3, 2, 1, 0}; !slices.Equal(strs, want) {
		t.Errorf("got strings %v, want %v", strs, want)
	}
	if len(asked) != 1 {
		t.Errorf("got %d different notes in one pass, want 1", len(asked))
	}
}

func TestFindNoteInOrderSkipsDisabledStrings(t *testing.T) {
	s := settings{enabled: [6]bool{1: true, 4: true}, lo: 0, hi: 12, inOrder: true}
	g := &findNote{}

	g.next(s)
	first := g.target.str
	g.next(s)
	second := g.target.str

	if first != 4 || second != 1 {
		t.Errorf("got strings %d then %d, want 4 then 1", first, second)
	}
}

func TestFindNoteInOrderMovesToNewNoteAfterLastString(t *testing.T) {
	s := settings{enabled: [6]bool{1: true, 4: true}, lo: 0, hi: 12, inOrder: true}
	g := &findNote{}

	g.next(s)
	before := noteAt(g.target.str, g.target.fret)
	g.next(s)
	g.next(s)
	after := noteAt(g.target.str, g.target.fret)

	if before == after {
		t.Errorf("still asking for %s after covering every string", after)
	}
}

func TestNameIntervalPerfectFourth(t *testing.T) {
	g := &nameInterval{pair: [2]pos{{5, 3}, {4, 3}}}

	answered, correct, _ := g.key("4", settings{})

	if !answered || !correct {
		t.Errorf("got answered=%v correct=%v, want both true", answered, correct)
	}
}

func TestNameIntervalShiftedMinor(t *testing.T) {
	for _, tc := range []struct {
		semitones int
		keys      []string
	}{
		{1, []string{"shift+2", "\"", "@"}},
		{3, []string{"shift+3", "#"}},
		{8, []string{"shift+6", "&", "^"}},
		{10, []string{"shift+7", "/"}},
	} {
		g := &nameInterval{pair: [2]pos{{5, 0}, {5, tc.semitones}}}
		for _, k := range tc.keys {
			answered, correct, _ := g.key(k, settings{})
			if !answered || !correct {
				t.Errorf("key %q should answer %s", k, intervalNames[tc.semitones])
			}
		}
	}
}

func TestNameIntervalTritone(t *testing.T) {
	g := &nameInterval{pair: [2]pos{{5, 3}, {4, 4}}}

	answered, correct, _ := g.key("t", settings{})

	if !answered || !correct {
		t.Errorf("got answered=%v correct=%v, want both true", answered, correct)
	}
}

func TestNameIntervalWrongGuess(t *testing.T) {
	g := &nameInterval{pair: [2]pos{{5, 3}, {4, 3}}}

	answered, correct, feedback := g.key("t", settings{})

	if !answered || correct {
		t.Errorf("got answered=%v correct=%v, want answered but wrong", answered, correct)
	}
	if want := "TT — that was P4, 5 semitones (string 6 fret 3 → string 5 fret 3)"; feedback != want {
		t.Errorf("got feedback %q, want %q", feedback, want)
	}
}

func TestNameIntervalNeedsTwoPositions(t *testing.T) {
	g := &nameInterval{}

	if g.next(settings{enabled: [6]bool{5: true}, lo: 3, hi: 3}) {
		t.Error("got an interval question from a single position")
	}
}

func TestBarreShapes(t *testing.T) {
	cases := []struct {
		chord barre
		name  string
		notes []pos
	}{
		{barre{0, 3}, "G major · E shape", []pos{{5, 3}, {4, 5}, {3, 5}, {2, 4}, {1, 3}, {0, 3}}},
		{barre{1, 3}, "G minor · E shape", []pos{{5, 3}, {4, 5}, {3, 5}, {2, 3}, {1, 3}, {0, 3}}},
		{barre{2, 3}, "G dominant 7th · E shape", []pos{{5, 3}, {4, 5}, {3, 3}, {2, 4}, {1, 3}, {0, 3}}},
		{barre{3, 3}, "G minor 7th · E shape", []pos{{5, 3}, {4, 5}, {3, 3}, {2, 3}, {1, 3}, {0, 3}}},
		{barre{4, 3}, "C major · A shape", []pos{{4, 3}, {3, 5}, {2, 5}, {1, 5}, {0, 3}}},
		{barre{5, 3}, "C minor · A shape", []pos{{4, 3}, {3, 5}, {2, 5}, {1, 4}, {0, 3}}},
		{barre{6, 3}, "C dominant 7th · A shape", []pos{{4, 3}, {3, 5}, {2, 3}, {1, 5}, {0, 3}}},
		{barre{7, 3}, "C minor 7th · A shape", []pos{{4, 3}, {3, 5}, {2, 3}, {1, 4}, {0, 3}}},
	}
	for _, c := range cases {
		if got := c.chord.name(); got != c.name {
			t.Errorf("got name %q, want %q", got, c.name)
		}
		if got := c.chord.notes(); !slices.Equal(got, c.notes) {
			t.Errorf("%s: got notes %v, want %v", c.name, got, c.notes)
		}
	}
}

func TestBarreChordAsksEnabledStringsLowToHigh(t *testing.T) {
	s := settings{enabled: [6]bool{2: true, 3: true, 4: true}, lo: 0, hi: 12}
	g := &barreChord{}

	var strs []int
	for range 3 {
		g.next(s)
		strs = append(strs, g.at.str)
	}

	if want := []int{4, 3, 2}; !slices.Equal(strs, want) {
		t.Errorf("got strings %v, want %v", strs, want)
	}
}

func TestBarreChordMovesToNewChordAfterLastString(t *testing.T) {
	s := settings{enabled: [6]bool{4: true}, lo: 0, hi: 12}
	g := &barreChord{}

	g.next(s)
	before := g.chord
	g.next(s)

	if g.chord == before {
		t.Errorf("still on %s after its last string", before.name())
	}
}

func TestBarreChordStaysWithinFretRange(t *testing.T) {
	s := settings{enabled: [6]bool{true, true, true, true, true, true}, lo: 5, hi: 7}
	g := &barreChord{}

	for range 200 {
		g.next(s)
		if g.at.fret < 5 || g.at.fret > 7 {
			t.Fatalf("got fret %d, outside frets 5-7", g.at.fret)
		}
	}
}

func TestNoBarreChordInOpenPosition(t *testing.T) {
	g := &barreChord{}

	if g.next(settings{enabled: [6]bool{true, true, true, true, true, true}, lo: 0, hi: 2}) {
		t.Error("got a barre chord within frets 0-2")
	}
}

func TestBarreChordNoteNamedCorrectly(t *testing.T) {
	g := &barreChord{nameNote: nameNote{at: pos{4, 5}}}

	answered, correct, _ := g.key("d", settings{})

	if !answered || !correct {
		t.Errorf("got answered=%v correct=%v, want both true", answered, correct)
	}
}

func TestChordToneFlatAnsweredWithSharpKey(t *testing.T) {
	g := &chordTone{q: chordQuestion{root: "C", typ: 1, tone: 0}}

	answered, correct, feedback := g.key("D", settings{})

	if !answered || !correct {
		t.Errorf("got answered=%v correct=%v, want both true", answered, correct)
	}
	if want := "Cm = C Eb G"; feedback != want {
		t.Errorf("got feedback %q, want %q", feedback, want)
	}
}

func TestChordToneWrongGuess(t *testing.T) {
	g := &chordTone{q: chordQuestion{root: "C", typ: 1, tone: 0}}

	answered, correct, _ := g.key("e", settings{})

	if !answered || correct {
		t.Errorf("got answered=%v correct=%v, want answered but wrong", answered, correct)
	}
}

func TestKeyChordAnsweredWithRoot(t *testing.T) {
	g := &keyChord{q: keyQuestion{key: "Eb", degree: 5}}

	answered, correct, feedback := g.key("c", settings{})

	if !answered || !correct {
		t.Errorf("got answered=%v correct=%v, want both true", answered, correct)
	}
	if want := "vi in Eb major = Cm"; feedback != want {
		t.Errorf("got feedback %q, want %q", feedback, want)
	}
}

func TestKeyChordWrongGuess(t *testing.T) {
	g := &keyChord{q: keyQuestion{key: "Eb", degree: 5}}

	answered, correct, _ := g.key("d", settings{})

	if !answered || correct {
		t.Errorf("got answered=%v correct=%v, want answered but wrong", answered, correct)
	}
}

func TestPseudoRandomAsksEveryPositionBeforeRepeating(t *testing.T) {
	s := settings{enabled: [6]bool{4: true, 5: true}, lo: 0, hi: 2, order: orderShuffled}
	g := &nameNote{}

	asked := map[pos]bool{}
	for range 6 {
		g.next(s)
		asked[g.at] = true
	}

	if len(asked) != 6 {
		t.Errorf("got %d different positions in 6 questions, want 6", len(asked))
	}
}

func TestPseudoRandomNeverRepeatsBackToBack(t *testing.T) {
	s := settings{enabled: [6]bool{5: true}, lo: 0, hi: 1, order: orderShuffled}
	g := &nameNote{}

	g.next(s)
	for range 200 {
		before := g.at
		g.next(s)
		if g.at == before {
			t.Fatalf("fret %d asked twice in a row", g.at.fret)
		}
	}
}

func TestSequentialWalksUpEachStringLowToHigh(t *testing.T) {
	s := settings{enabled: [6]bool{4: true, 5: true}, lo: 0, hi: 1, order: orderSequential}
	g := &nameNote{}

	var asked []pos
	for range 5 {
		g.next(s)
		asked = append(asked, g.at)
	}

	if want := []pos{{5, 0}, {5, 1}, {4, 0}, {4, 1}, {5, 0}}; !slices.Equal(asked, want) {
		t.Errorf("got positions %v, want %v", asked, want)
	}
}

func TestSequentialStartsOverWhenSelectionChanges(t *testing.T) {
	g := &nameNote{}

	g.next(settings{enabled: [6]bool{5: true}, lo: 0, hi: 2, order: orderSequential})
	g.next(settings{enabled: [6]bool{5: true}, lo: 0, hi: 3, order: orderSequential})

	if want := (pos{5, 0}); g.at != want {
		t.Errorf("got string %d fret %d, want the first position again", g.at.str+1, g.at.fret)
	}
}

func TestFindNoteInOrderPseudoRandomSweepsEveryNoteBeforeRepeating(t *testing.T) {
	s := settings{enabled: [6]bool{5: true}, lo: 0, hi: 11, inOrder: true, order: orderShuffled}
	g := &findNote{}

	asked := map[string]bool{}
	for range 12 {
		g.next(s)
		asked[noteAt(g.target.str, g.target.fret)] = true
	}

	if len(asked) != 12 {
		t.Errorf("got %d different notes in 12 questions, want 12", len(asked))
	}
}

func TestFindNoteInOrderSequentialSweepsNotesUpTheNeck(t *testing.T) {
	s := settings{enabled: [6]bool{4: true, 5: true}, lo: 0, hi: 12, inOrder: true, order: orderSequential}
	g := &findNote{}

	var asked []pos
	for range 4 {
		g.next(s)
		asked = append(asked, g.target)
	}

	if want := []pos{{5, 0}, {4, 7}, {5, 1}, {4, 8}}; !slices.Equal(asked, want) {
		t.Errorf("got positions %v, want E on both strings then F on both: %v", asked, want)
	}
}

func TestNameIntervalPseudoRandomAsksEveryPairBeforeRepeating(t *testing.T) {
	s := settings{enabled: [6]bool{5: true}, lo: 0, hi: 2, order: orderShuffled}
	g := &nameInterval{}

	asked := map[[2]pos]bool{}
	for range 3 {
		g.next(s)
		asked[g.pair] = true
	}

	if len(asked) != 3 {
		t.Errorf("got %d different pairs in 3 questions, want 3", len(asked))
	}
}

func TestBarreChordPseudoRandomPlaysEveryChordBeforeRepeating(t *testing.T) {
	s := settings{enabled: [6]bool{5: true}, lo: 1, hi: 4, order: orderShuffled}
	g := &barreChord{}

	played := map[barre]bool{}
	for range 8 {
		g.next(s)
		played[g.chord] = true
	}

	if len(played) != 8 {
		t.Errorf("got %d different chords in 8 questions, want 8", len(played))
	}
}

func TestBarreChordSequentialMovesUpTheNeckShapeByShape(t *testing.T) {
	s := settings{enabled: [6]bool{5: true}, lo: 1, hi: 4, order: orderSequential}
	g := &barreChord{}

	var played []string
	for range 3 {
		g.next(s)
		played = append(played, g.chord.name())
	}

	if want := []string{"F major · E shape", "F# major · E shape", "F minor · E shape"}; !slices.Equal(played, want) {
		t.Errorf("got chords %v, want %v", played, want)
	}
}

func TestChordToneSequentialGoesThroughEachChordToneByTone(t *testing.T) {
	s := settings{order: orderSequential}
	g := &chordTone{}

	var asked []chordQuestion
	for range 3 {
		g.next(s)
		asked = append(asked, g.q)
	}

	if want := []chordQuestion{{"C", 0, 0}, {"C", 0, 1}, {"C", 1, 0}}; !slices.Equal(asked, want) {
		t.Errorf("got questions %v, want %v", asked, want)
	}
}

func TestKeyChordPseudoRandomAsksEveryDegreeOfEveryKeyBeforeRepeating(t *testing.T) {
	s := settings{order: orderShuffled}
	g := &keyChord{}

	asked := map[keyQuestion]bool{}
	for range 72 {
		g.next(s)
		asked[g.q] = true
	}

	if len(asked) != 72 {
		t.Errorf("got %d different questions in 72, want 72", len(asked))
	}
}

func TestChordGameOpensSetupWithOnlyTheOrderSetting(t *testing.T) {
	m := model{choice: 4}

	m = m.updateMenu("enter")

	if m.screen != setupScreen {
		t.Fatal("chord tones started without showing the setup screen")
	}
	if view := m.setupView(); !strings.Contains(view, "> Order") || strings.Contains(view, "Strings") {
		t.Errorf("want only the order setting, got:\n%s", view)
	}
}

func TestSpaceOnOrderRowCyclesThroughTheOrders(t *testing.T) {
	m := model{screen: setupScreen, cursor: orderRow}

	var orders []int
	for range 3 {
		m = m.updateSetup("space")
		orders = append(orders, m.settings.order)
	}

	if want := []int{orderShuffled, orderSequential, orderRandom}; !slices.Equal(orders, want) {
		t.Errorf("got orders %v, want %v", orders, want)
	}
}

func TestSpaceOnStringOrderRowStillTogglesStringOrder(t *testing.T) {
	m := model{screen: setupScreen, choice: 1, cursor: stringOrderRow}

	m = m.updateSetup("space")

	if !m.settings.inOrder || m.settings.order != orderRandom {
		t.Errorf("got inOrder=%v order=%d, want string order on and question order untouched", m.settings.inOrder, m.settings.order)
	}
}

func TestScoreSpellsOutGuessedAndCorrect(t *testing.T) {
	m := model{settings: settings{enabled: [6]bool{5: true}, lo: 3, hi: 3}}.start()

	m = m.updatePlay("g")
	m = m.updatePlay("a")

	if want := "2 guessed · 1 correct"; !strings.Contains(m.playView(), want) {
		t.Errorf("score %q missing from:\n%s", want, m.playView())
	}
}
