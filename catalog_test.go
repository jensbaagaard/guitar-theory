package main

import (
	"bytes"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func TestEveryCatalogMelodyCanBeCompleted(t *testing.T) {
	if len(melodies) < 101 {
		t.Fatalf("got %d melodies, want the starter and at least 100 more", len(melodies))
	}
	keys := []string{"1", "shift+2", "2", "shift+3", "3", "4", "t", "5", "shift+6", "6", "shift+7", "7", "8"}
	titles, contours := map[string]bool{}, map[string]string{}
	for i, tune := range melodies {
		t.Run(tune.title, func(t *testing.T) {
			if tune.title == "" || titles[tune.title] || tune.bpm <= 0 || tune.beatUnit <= 0 || tune.beatsPerBar <= 0 || len(tune.notes) < 2 {
				t.Fatal("invalid catalog entry or duplicate title")
			}
			titles[tune.title] = true
			if tune.pickup < 0 || tune.pickup >= tune.barLength() {
				t.Fatal("invalid pickup")
			}
			m, _ := (model{cursor: i}).updateMelodyLibrary("enter")
			m, _ = m.updateMelody("space")
			var contour []byte
			for j, n := range tune.notes {
				if n.duration <= 0 || n.rest < 0 || n.midi < 0 || n.midi > 127 {
					t.Fatalf("invalid note %d: %+v", j+1, n)
				}
				if j == 0 {
					continue
				}
				delta := n.midi - tune.notes[j-1].midi
				distance := max(delta, -delta)
				if distance >= len(keys) {
					t.Fatalf("interval %d spans %d semitones", j, distance)
				}
				contour = append(contour, byte(delta+12))
				m, _ = m.updateMelody(keys[distance])
				if m.right != j {
					t.Fatalf("could not advance past note %d", j+1)
				}
			}
			if other, ok := contours[string(contour)]; ok {
				t.Fatalf("repeats the tune of %s", other)
			}
			contours[string(contour)] = tune.title
			if !m.melodyComplete() {
				t.Fatal("missing completion")
			}
			for line := 0; line <= tune.lastRevealedLine(len(tune.notes)-1); line++ {
				staff := tune.staff(line, len(tune.notes))
				if staff == "" || lipgloss.Width(staff) > 76 {
					t.Fatalf("staff line %d does not fit an 80-column terminal", line)
				}
			}
		})
	}
}

func TestCatalogPageNavigation(t *testing.T) {
	m := model{screen: melodyLibraryScreen, tuneRow: pickRow, height: 18}
	for _, key := range []rune{tea.KeyPgDown, tea.KeyPgDown, tea.KeyEnd, tea.KeyPgUp, tea.KeyHome} {
		prior := m.cursor
		m, _ = melodyKey(t, m, key)
		if prior == m.cursor || !strings.Contains(m.View().Content, "> "+melodies[m.cursor].title) || lipgloss.Height(m.View().Content) > m.height {
			t.Fatalf("selection %d was not visible after key %v", m.cursor, key)
		}
		if key == tea.KeyEnd && m.cursor != len(melodies)-1 {
			t.Fatal("end did not reach the last melody")
		}
	}
	m, _ = melodyKey(t, m, tea.KeyEnd)
	m, _ = melodyKey(t, m, tea.KeyEnter)
	if m.melody.tune != &melodies[len(melodies)-1] {
		t.Fatal("opened a different song than the one selected")
	}
	m, _ = melodyKey(t, m, tea.KeyEsc)
	if !strings.Contains(m.melodyLibraryView(), "> "+melodies[len(melodies)-1].title) {
		t.Fatal("returning to the library lost the selection")
	}
}

func TestCatalogRestAndPickup(t *testing.T) {
	tune := score("Example", 120, 6, 8, 2, "G4/2 C5/6 R/4 D5/2")
	if tune.onset(0) != 10 || tune.onset(1) != 12 || tune.onset(2) != 22 || tune.barCount() != 2 {
		t.Fatal("pickup and silence should determine the positions within the bars")
	}
	if len(tune.notes) != 3 || tune.intervalEndingAt(2) != 2 || !strings.Contains(tune.staff(0, 3), "𝄽") {
		t.Fatal("a written rest should be visible and skipped by the interval quiz")
	}
	wav := renderWAV(tune.notes, tune.bpm, sounds[0])
	offset := func(ticks int) int { return 44 + 2*(ticks*sampleRate*15/tune.bpm) }
	// The sound starts on the pickup; the first two notes occupy eight sixteenths.
	silence := wav[offset(8) : offset(12)-2]
	if !bytes.Equal(silence, make([]byte, len(silence))) {
		t.Fatal("expected silence during the written rest")
	}
}
