package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strings"

	tea "charm.land/bubbletea/v2"
)

const melodyModeName = "Melody intervals"
const giveUpButton = "g give up"

const (
	randomRow = iota
	pickRow
	soundRow
)

var soundSample = melody{bpm: 120, notes: []scoreNote{{60, 4, 0}, {67, 8, 0}}}

type scoreNote struct {
	midi     int
	duration int // sounding length in sixteenth notes
	rest     int // silence following this note, in sixteenths
}

type melody struct {
	title       string
	bpm         int // quarter notes per minute
	beatsPerBar int
	beatUnit    int // time signature denominator
	pickup      int // length of an opening partial bar, in sixteenths
	notes       []scoreNote
}

func (t melody) intervalEndingAt(i int) int {
	delta := t.notes[i].midi - t.notes[i-1].midi
	return max(delta, -delta)
}

type melodyRound struct {
	tune     *melody
	pair     int // index of the first note in the current pair
	line     int
	audio    context.Context
	cancel   context.CancelFunc
	full     bool
	audioErr string
}

type playbackEnded struct {
	request context.Context
	err     error
}

func (r *melodyRound) stop() {
	if r.cancel != nil {
		r.cancel()
		r.audio, r.cancel = nil, nil
	}
}

func (m model) startMelody(tune *melody) (model, tea.Cmd) {
	m.melody.stop()
	m.screen = melodyPlayScreen
	m.right, m.total, m.feedback = 0, 0, ""
	m.melody = melodyRound{tune: tune}
	cmd := m.playClip(true)
	return m, cmd
}

func (m model) updateMelodyMenu(k string) (model, tea.Cmd) {
	switch k {
	case "up", "k":
		m.tuneRow = max(m.tuneRow-1, randomRow)
	case "down", "j":
		m.tuneRow = min(m.tuneRow+1, soundRow)
	case "esc":
		m.melody.stop()
		m.screen = menuScreen
	case "enter", "space":
		switch m.tuneRow {
		case randomRow:
			return m.startMelody(&melodies[rand.IntN(len(melodies))])
		case pickRow:
			m.screen = melodyLibraryScreen
		case soundRow:
			m.sound = (m.sound + 1) % len(sounds)
			m.melody.tune = &soundSample
			cmd := m.playClip(true)
			return m, cmd
		}
	}
	return m, nil
}

func (m model) melodyMenuView() string {
	return fmt.Sprintf("%s Random melody\n%s Pick a melody\n\n%s Sound  %s\n\n%s", pointer(m.tuneRow == randomRow), pointer(m.tuneRow == pickRow), pointer(m.tuneRow == soundRow), sounds[m.sound].name, dimStyle.Render("↑/↓ move · space change sound · enter select · esc games · q quit"))
}

func (m model) updateMelodyLibrary(k string) (model, tea.Cmd) {
	switch k {
	case "up", "k":
		m.cursor = max(0, m.cursor-1)
	case "down", "j":
		m.cursor = min(len(melodies)-1, m.cursor+1)
	case "pgup":
		m.cursor = max(0, m.cursor-m.libraryPageSize())
	case "pgdown":
		m.cursor = min(len(melodies)-1, m.cursor+m.libraryPageSize())
	case "home":
		m.cursor = 0
	case "end":
		m.cursor = len(melodies) - 1
	case "esc":
		m.screen = melodyMenuScreen
	case "enter":
		return m.startMelody(&melodies[m.cursor])
	}
	return m, nil
}

func (m model) libraryPageSize() int {
	if m.height == 0 {
		return 16
	}
	return max(1, m.height-8)
}

func (m model) melodyLibraryView() string {
	var b strings.Builder
	size := m.libraryPageSize()
	start := m.cursor / size * size
	fmt.Fprintf(&b, "Pick a melody · %d of %d\n\n", m.cursor+1, len(melodies))
	for i := start; i < min(start+size, len(melodies)); i++ {
		fmt.Fprintf(&b, "%s %s\n", pointer(i == m.cursor), melodies[i].title)
	}
	b.WriteString("\n" + dimStyle.Render("↑/↓ move · pgup/pgdn page · enter listen · esc back · q quit"))
	return b.String()
}

func (m model) melodyComplete() bool {
	return m.melody.pair == len(m.melody.tune.notes)-1
}

func (m *model) playClip(full bool) tea.Cmd {
	r := &m.melody
	r.stop()
	ctx, cancel := context.WithCancel(context.Background())
	r.audio, r.cancel, r.full, r.audioErr = ctx, cancel, full, ""
	clip, bpm, voice := r.tune.notes, r.tune.bpm, sounds[m.sound]
	if !full {
		clip = clip[r.pair : r.pair+2]
	}
	return func() tea.Msg {
		return playbackEnded{ctx, playNotes(ctx, clip, bpm, voice)}
	}
}

func (m model) finishPlayback(msg playbackEnded) (model, tea.Cmd) {
	r := &m.melody
	if m.screen != melodyPlayScreen || r.audio != msg.request {
		return m, nil
	}
	r.stop()
	if msg.err != nil {
		r.audioErr = msg.err.Error()
	} else if r.full && !m.melodyComplete() {
		cmd := m.playClip(false)
		return m, cmd
	}
	return m, nil
}

func (m model) updateMelody(k string) (model, tea.Cmd) {
	r := &m.melody
	switch k {
	case "esc":
		r.stop()
		m.screen = melodyMenuScreen
		if m.tuneRow == pickRow {
			m.screen = melodyLibraryScreen
		}
		return m, nil
	case "p":
		cmd := m.playClip(true)
		return m, cmd
	case "left", "right":
		last := r.tune.lastRevealedLine(r.pair)
		if k == "left" {
			r.line = max(0, r.line-1)
		} else {
			r.line = min(last, r.line+1)
		}
		return m, nil
	}
	if m.melodyComplete() {
		if k == "enter" {
			return m.startMelody(r.tune)
		}
		return m, nil
	}
	if k == "space" {
		cmd := m.playClip(false)
		return m, cmd
	}
	if r.audio != nil && r.full && k != "g" {
		return m, nil
	}
	answer := r.tune.intervalEndingAt(r.pair + 1)
	if k == "g" {
		m.feedback = "Revealed " + intervalNames[answer]
		r.audioErr = ""
	} else {
		guess, ok := intervalKeys[k]
		if k == "1" {
			guess, ok = 0, true
		}
		if !ok || r.audioErr != "" {
			return m, nil
		}
		m.total++
		if guess != answer {
			m.feedback = badStyle.Render("✗ " + intervalNames[guess] + " · Try again")
			return m, nil
		}
		m.right++
		m.feedback = okStyle.Render("✓ " + intervalNames[guess])
	}
	r.pair++
	r.line = r.tune.staffLine(r.pair)
	if m.melodyComplete() {
		r.stop()
		return m, nil
	}
	cmd := m.playClip(false)
	return m, cmd
}

func (m model) melodyView() string {
	r := m.melody
	tune := r.tune
	firstBar := r.line*tune.barsPerLine() + 1
	lastBar := min(firstBar+tune.barsPerLine()-1, tune.barCount())
	heading := fmt.Sprintf("%s\nTreble · %d/%d · Bars %d–%d of %d", tune.title, tune.beatsPerBar, tune.beatUnit, firstBar, lastBar, tune.barCount())
	if tune.lastRevealedLine(r.pair) > 0 {
		heading += " · ←/→ browse"
	}
	status := ""
	help := "1 unison · " + helpIntervalKeys + "\nspace play pair · p play melody"
	switch {
	case m.melodyComplete():
		status = "Melody complete!"
		help = "enter play again · p play melody"
	case r.audio != nil && r.full:
		status = "Listen to the melody…"
		help = "space start this pair now"
	case r.audio != nil:
		status = fmt.Sprintf("Listen to notes %d and %d · Guess the interval anytime", r.pair+1, r.pair+2)
	default:
		status = fmt.Sprintf("Notes %d and %d · Which interval, in either direction?", r.pair+1, r.pair+2)
	}
	if r.audioErr != "" {
		status += "\n" + badStyle.Render(r.audioErr)
	}
	footer := dimStyle.Render(help + " · esc back · q quit")
	if !m.melodyComplete() {
		footer = giveUpButton + " · " + footer
	}
	return fmt.Sprintf("%s\n\n%s\n%s\n%d guessed · %d correct · %d skipped  %s\n\n%s", heading, tune.staff(r.line, r.pair+1), status, m.total, m.right, r.pair-m.right, m.feedback, footer)
}
