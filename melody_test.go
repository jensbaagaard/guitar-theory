package main

import (
	"encoding/binary"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func melodyKey(t *testing.T, m model, code rune) (model, tea.Cmd) {
	t.Helper()
	next, cmd := m.Update(tea.KeyPressMsg{Code: code})
	return next.(model), cmd
}

func TestMelodyRound(t *testing.T) {
	m := model{choice: len(games) - 1}
	m, _ = melodyKey(t, m, tea.KeyDown)
	m, _ = melodyKey(t, m, tea.KeyEnter)
	m, _ = melodyKey(t, m, tea.KeyDown)
	m, _ = melodyKey(t, m, tea.KeyEnter)
	if m.screen != melodyLibraryScreen || !strings.Contains(m.View().Content, melodies[0].title) {
		t.Fatal("melody library missing from pick a melody")
	}
	m, cmd := melodyKey(t, m, tea.KeyEnter)
	if cmd == nil || !m.melody.full {
		t.Fatal("expected to hear the full melody first")
	}
	m, _ = melodyKey(t, m, '1')
	if m.total != 0 {
		t.Fatal("the full melody preview accepted an interval guess")
	}
	m, cmd = m.finishPlayback(playbackEnded{request: m.melody.audio})
	if cmd == nil || m.melody.full {
		t.Fatal("preview did not lead into the first pair")
	}
	firstClip := m.melody.audio
	staff := func() string { return m.melody.tune.staff(m.melody.line, m.melody.pair+1) }
	heads := func(s string) int { return strings.Count(s, "●") + strings.Count(s, "○") }
	first := staff()
	m, _ = melodyKey(t, m, '5')
	if m.right != 0 || m.total != 1 || staff() != first || heads(first) != 1 {
		t.Fatal("an incorrect answer changed the starting note or progress")
	}
	if m.melody.audio != firstClip || firstClip.Err() != nil {
		t.Fatal("an incorrect guess interrupted the playing pair")
	}
	// The outer phrase, then its transition into the middle phrase.
	// A Danish text-only terminal sends a double quote for Shift+2.
	outer, middle := `15121221"1212`, `121"12`
	answers := outer + "5" + middle + "4" + middle + "2" + outer
	for i, answer := range answers {
		playing := m.melody.audio
		m, cmd = melodyKey(t, m, answer)
		if m.right != i+1 {
			t.Fatalf("interval %d, key %q: %s", i+1, answer, m.feedback)
		}
		if playing.Err() == nil {
			t.Fatal("a correct guess left the previous pair playing")
		}
		if m.right < len(answers) && (cmd == nil || m.melody.audio == nil || m.melody.full) {
			t.Fatal("missing next pair")
		}
	}
	if cmd != nil || m.melody.audio != nil || !m.melodyComplete() || m.total != 42 || m.melody.line != 2 || !strings.Contains(m.melodyView(), "Melody complete") {
		t.Fatal("last interval did not finish the score")
	}
	for i := 2; i >= 0; i-- {
		if m.melody.line != i || heads(staff()) != 14 {
			t.Fatalf("incomplete staff on line %d", i+1)
		}
		m, _ = melodyKey(t, m, tea.KeyLeft)
	}
	m, cmd = melodyKey(t, m, tea.KeyEnter)
	if cmd == nil || m.right != 0 || m.total != 0 || staff() != first {
		t.Fatal("restart did not reset the round")
	}
	m.melody.stop()
}

func TestRandomMelodyIsTheDefault(t *testing.T) {
	m := model{choice: len(games)}
	m, _ = melodyKey(t, m, tea.KeyEnter)
	if menu := m.View().Content; !strings.Contains(menu, "> Random melody") || !strings.Contains(menu, "  Pick a melody") {
		t.Fatal("random melody is not preselected above pick a melody")
	}
	m, cmd := melodyKey(t, m, tea.KeyEnter)
	if cmd == nil || !m.melody.full || !strings.Contains(m.View().Content, m.melody.tune.title) {
		t.Fatal("enter did not start a melody")
	}
	m, _ = melodyKey(t, m, tea.KeyEsc)
	if !strings.Contains(m.View().Content, "> Random melody") {
		t.Fatal("leaving a random melody did not return to the melody menu")
	}
}

func TestRandomMelodyVaries(t *testing.T) {
	heard := map[*melody]bool{}
	for range 20 {
		m, _ := melodyKey(t, model{screen: melodyMenuScreen}, tea.KeyEnter)
		m.melody.stop()
		heard[m.melody.tune] = true
	}
	if len(heard) < 2 {
		t.Fatal("random melody kept choosing the same tune")
	}
}

func TestSoundRowCyclesThroughTheSounds(t *testing.T) {
	m := model{screen: melodyMenuScreen}
	m, _ = melodyKey(t, m, tea.KeyDown)
	m, _ = melodyKey(t, m, tea.KeyDown)
	if !strings.Contains(m.View().Content, "> Sound  "+sounds[0].name) {
		t.Fatal("sound row does not show the default sound")
	}
	m, cmd := melodyKey(t, m, tea.KeySpace)
	if cmd == nil || !strings.Contains(m.View().Content, "> Sound  "+sounds[1].name) {
		t.Fatal("space did not switch to the next sound and play a sample")
	}
	for range len(sounds) - 1 {
		m, _ = melodyKey(t, m, tea.KeySpace)
	}
	m.melody.stop()
	if !strings.Contains(m.View().Content, "> Sound  "+sounds[0].name) {
		t.Fatal("the last sound did not wrap around to the first")
	}
}

func TestEverySoundIsDistinctAndAudibleWithoutClipping(t *testing.T) {
	heard := map[string]bool{}
	for _, voice := range sounds {
		wav := renderWAV([]scoreNote{{69, 4, 0}}, 120, voice)
		peak := 0
		for i := 44; i < len(wav); i += 2 {
			sample := int(int16(binary.LittleEndian.Uint16(wav[i:])))
			peak = max(peak, sample, -sample)
		}
		if peak < 6000 || peak > 12000 {
			t.Errorf("%s peaks at %d of 32767", voice.name, peak)
		}
		if heard[string(wav)] {
			t.Errorf("%s sounds identical to another sound", voice.name)
		}
		heard[string(wav)] = true
	}
}

func TestGiveUpCurrentMelodyInterval(t *testing.T) {
	tune := melody{beatsPerBar: 4, beatUnit: 4, notes: []scoreNote{{60, 4, 0}, {67, 4, 0}, {67, 4, 0}, {65, 4, 0}}}
	m := model{screen: melodyPlayScreen, melody: melodyRound{tune: &tune}}
	size := tea.WindowSizeMsg{Width: 40, Height: 18}
	resized, _ := m.Update(size)
	m = resized.(model)
	m, _ = melodyKey(t, m, tea.KeySpace)
	playing := m.melody.audio
	m, _ = melodyKey(t, m, '3') // a wrong guess before giving up
	view := m.View()
	before, after, found := strings.Cut(view.Content, giveUpButton)
	footerLine, _, _ := strings.Cut(after, "\n")
	if !found || !strings.Contains(footerLine, "1 unison") || view.MouseMode != tea.MouseModeCellMotion {
		t.Fatal("expected the clickable give-up shortcut with the interval controls during playback")
	}
	x := lipgloss.Width(before[strings.LastIndexByte(before, '\n')+1:])
	y := strings.Count(before, "\n")
	if x+len(giveUpButton) > size.Width || y >= size.Height {
		t.Fatal("give-up shortcut fell outside the visible terminal")
	}
	next, cmd := m.Update(tea.MouseClickMsg{X: x - 1, Y: y, Button: tea.MouseLeft})
	if cmd != nil || next.(model).melody.pair != 0 {
		t.Fatal("click outside the button skipped an interval")
	}
	next, cmd = m.Update(tea.MouseClickMsg{X: x + 1, Y: y, Button: tea.MouseLeft})
	m = next.(model)
	if cmd == nil || playing.Err() == nil || m.melody.pair != 1 || m.right != 0 || m.total != 1 ||
		!strings.Contains(m.melodyView(), "Revealed P5") || !strings.Contains(m.melodyView(), "Listen to notes 2 and 3") {
		t.Fatal("giving up should reveal the fifth and play the next pair")
	}
	m, _ = m.finishPlayback(playbackEnded{request: m.melody.audio})
	m, _ = melodyKey(t, m, '1')
	if m.melody.pair != 2 || m.right != 1 {
		t.Fatal("expected a correct unison after the skipped fifth")
	}
	m, _ = m.finishPlayback(playbackEnded{request: m.melody.audio})
	m, cmd = melodyKey(t, m, 'g')
	completed := m.melodyView()
	if cmd != nil || !m.melodyComplete() || strings.Contains(completed, giveUpButton) ||
		!strings.Contains(completed, "P5  P1  M2") || !strings.Contains(completed, "2 guessed · 1 correct · 2 skipped") {
		t.Fatalf("unexpected completed round:\n%s", completed)
	}
	m, _ = melodyKey(t, m, tea.KeyEnter)
	if m.melody.pair != 0 || m.total != 0 || m.right != 0 {
		t.Fatal("restarting should reset progress and scoring")
	}
	m.melody.stop()
}

func TestGiveUpDuringMelodyPreview(t *testing.T) {
	m, _ := (model{}).updateMelodyLibrary("enter")
	preview := m.melody.audio
	if !strings.Contains(m.View().Content, giveUpButton) {
		t.Fatal("missing give-up shortcut during preview")
	}
	m, cmd := melodyKey(t, m, 'g')
	if cmd == nil || preview.Err() == nil || m.melody.full || m.melody.pair != 1 || m.right != 0 {
		t.Fatal("giving up during preview should skip only the current interval")
	}
	m.melody.stop()
}

func TestMinorIntervalUsesReportedNumberKey(t *testing.T) {
	tune := melody{beatsPerBar: 4, beatUnit: 4, notes: []scoreNote{{60, 4, 0}, {70, 4, 0}}}
	m := model{screen: melodyPlayScreen, melody: melodyRound{tune: &tune}}
	// A US terminal with modifier reporting identifies Shift+7 even though
	// '&' alone is Shift+6 on a Danish keyboard.
	next, _ := m.Update(tea.KeyPressMsg{Code: '7', Mod: tea.ModShift, Text: "&"})
	if got := next.(model); got.right != 1 || got.total != 1 {
		t.Fatal("Shift+7 should submit a minor seventh in one keypress")
	}
}

func TestStaffLabelsSolvedIntervalsUnderTheirEndingNotes(t *testing.T) {
	tune := melodies[0]
	for _, tc := range []struct {
		line, revealed int
		want           string
	}{
		{0, 1, ""},
		{0, 2, "      P1"},
		{0, 5, "      P1  P5  P1   M2"},
		{1, 15, "  P5"}, // from the last C on the previous line to G
	} {
		rows := strings.Split(tune.staff(tc.line, tc.revealed), "\n")
		if got := rows[len(rows)-1]; got != tc.want {
			t.Errorf("line %d, %d revealed: got %q, want %q", tc.line, tc.revealed, got, tc.want)
		}
	}
	if tune.staff(0, 14) != tune.staff(0, len(tune.notes)) {
		t.Error("completed line changed after later notes were revealed")
	}
}

func TestMelodyPlaybackReplacement(t *testing.T) {
	m, _ := (model{tuneRow: pickRow}).updateMelodyLibrary("enter")
	intro := m.melody.audio
	m, _ = melodyKey(t, m, tea.KeySpace)
	pair := m.melody.audio
	if intro.Err() == nil || m.melody.full || intro == pair {
		t.Fatal("space did not skip the preview")
	}
	m, cmd := m.finishPlayback(playbackEnded{request: intro, err: errors.New("old error")})
	if cmd != nil || m.melody.audio != pair || m.melody.audioErr != "" {
		t.Fatal("obsolete playback affected the current pair")
	}
	m, _ = m.finishPlayback(playbackEnded{request: pair, err: errors.New("audio unavailable")})
	m, _ = melodyKey(t, m, '1')
	if m.right != 0 || !strings.Contains(m.melodyView(), "audio unavailable") {
		t.Fatal("audio failure should be visible and allow a retry")
	}
	m, cmd = melodyKey(t, m, 'p')
	if cmd == nil || !m.melody.full || m.melody.audioErr != "" {
		t.Fatal("replay did not retry playback")
	}
	replay := m.melody.audio
	m, _ = melodyKey(t, m, tea.KeyEsc)
	m, cmd = m.finishPlayback(playbackEnded{request: replay})
	if replay.Err() == nil || cmd != nil || m.screen != melodyLibraryScreen {
		t.Fatal("leaving the round did not stop playback")
	}
}

func TestMelodyRendersPitchAndDuration(t *testing.T) {
	clip := []scoreNote{{69, 4, 0}, {69, 8, 0}}
	wav := renderWAV(clip, 120, sounds[0])
	data := wav[44:]
	if string(wav[:4]) != "RIFF" || string(wav[8:12]) != "WAVE" ||
		int(binary.LittleEndian.Uint32(wav[40:])) != len(data) || len(data) != 3*sampleRate {
		t.Fatalf("unexpected WAV header or duration, got %d bytes", len(wav))
	}
	// Count positive crossings in a quarter-second window of the first A4.
	crossings := 0
	previous := int16(0)
	for i := sampleRate / 10; i < sampleRate/10+sampleRate/4; i++ {
		sample := int16(binary.LittleEndian.Uint16(data[2*i:]))
		if previous <= 0 && sample > 0 {
			crossings++
		}
		previous = sample
	}
	if crossings < 109 || crossings > 111 {
		t.Fatalf("expected 440 Hz, counted %d cycles in 0.25 seconds", crossings)
	}
	tune := melody{beatsPerBar: 4, beatUnit: 4, notes: []scoreNote{{60, 4, 0}, {67, 8, 0}}}
	rows := strings.Split(tune.staff(0, 2), "\n")
	if []rune(rows[10])[2] != '●' || []rune(rows[6])[6] != '○' {
		t.Fatal("expected a quarter note on middle C and a half note on G4")
	}
}
