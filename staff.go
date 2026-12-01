package main

import "strings"

func (t melody) barLength() int { return t.beatsPerBar * 16 / t.beatUnit }

func (t melody) firstOnset() int {
	if t.pickup > 0 {
		return t.barLength() - t.pickup
	}
	return 0
}

// Use two columns per sixteenth for closely spaced notes so interval labels fit.
func (t melody) columnsPerTick() int {
	if t.firstOnset()%2 != 0 {
		return 2
	}
	for _, n := range t.notes {
		if n.duration%2 != 0 || n.rest%2 != 0 {
			return 2
		}
	}
	return 1
}

func (t melody) barsPerLine() int {
	barWidth := t.barLength()*t.columnsPerTick() + 1
	return min(4, max(1, 68/barWidth))
}

func (t melody) onset(index int) int {
	tick := t.firstOnset()
	for _, n := range t.notes[:index] {
		tick += n.duration + n.rest
	}
	return tick
}

func (t melody) barCount() int {
	return (t.onset(len(t.notes)) + t.barLength() - 1) / t.barLength()
}

func (t melody) staffLine(index int) int {
	return t.onset(index) / (t.barsPerLine() * t.barLength())
}

func (t melody) lastRevealedLine(index int) int {
	return (t.onset(index+1) - 1) / (t.barsPerLine() * t.barLength())
}

// Row zero is the treble staff's top line (F5). Each letter moves one row.
func trebleRow(midi int) int {
	steps := [...]int{0, 0, 1, 1, 2, 3, 3, 4, 4, 5, 5, 6}
	return 10 - (midi/12-5)*7 - steps[midi%12]
}

func (t melody) staff(line, revealed int) string {
	bar := t.barLength()
	barsPerLine := t.barsPerLine()
	columns := t.columnsPerTick()
	start := line * barsPerLine * bar
	bars := min(barsPerLine, t.barCount()-line*barsPerLine)
	barWidth := columns*bar + 1
	width := bars*barWidth + 1
	// Include ledger lines for the revealed notes only.
	top, bottom := 0, 8
	type symbol struct {
		midi, duration, x, y int
		continuation         bool
	}
	var placed []symbol
	labels := []byte(strings.Repeat(" ", width))
	// Divide held notes at bar lines and tie together lengths that need more
	// than one notehead. Only the attack of a new pitch gets an interval label.
	place := func(onset, duration, midi, index int) {
		continuation := false
		for duration > 0 {
			room := min(duration, bar-onset%bar)
			length := 1
			for _, value := range [...]int{24, 16, 12, 8, 6, 4, 3, 2, 1} {
				if value <= room {
					length = value
					break
				}
			}
			offset := onset - start
			if offset >= 0 && offset < bars*bar {
				x := (offset/bar)*barWidth + columns*(offset%bar) + 2
				y := 4
				if midi >= 0 {
					y = trebleRow(midi)
					top, bottom = min(top, y), max(bottom, y)
					if continuation {
						bottom = max(bottom, y+1)
					}
					if !continuation && index > 0 {
						copy(labels[x:], intervalNames[t.intervalEndingAt(index)])
					}
				}
				placed = append(placed, symbol{midi, length, x, y, continuation})
			}
			onset += length
			duration -= length
			continuation = true
		}
	}
	onset := t.firstOnset()
	for i, n := range t.notes[:revealed] {
		place(onset, n.duration, n.midi, i)
		onset += n.duration
		place(onset, n.rest, -1, i)
		onset += n.rest
	}

	rows := make([][]rune, bottom-top+1)
	for i := range rows {
		y := top + i
		rows[i] = []rune(strings.Repeat(" ", width))
		if y < 0 || y > 8 {
			continue
		}
		for x := range rows[i] {
			switch {
			case x%barWidth == 0:
				rows[i][x] = '│'
			case y%2 == 0:
				rows[i][x] = '─'
			}
		}
	}
	// Accidentals last for one bar and octave in these C-signature scores.
	accidentals := map[int]bool{}
	prevBar := -1
	for _, n := range placed {
		if currentBar := n.x / barWidth; currentBar != prevBar {
			clear(accidentals)
			prevBar = currentBar
		}
		dotted := n.duration == 3 || n.duration == 6 || n.duration == 12 || n.duration == 24
		if n.midi < 0 {
			mark := '𝄽'
			switch {
			case n.duration >= 16:
				mark = '𝄻'
			case n.duration >= 8:
				mark = '𝄼'
			case n.duration < 2:
				mark = '𝄿'
			case n.duration < 4:
				mark = '𝄾'
			}
			rows[n.y-top][n.x] = mark
			if dotted {
				rows[n.y-top][n.x+1] = '·'
			}
			continue
		}
		for y := min(n.y, 0); y <= max(8, n.y); y++ {
			if (y < 0 || y > 8) && y%2 == 0 {
				rows[y-top][n.x-1], rows[y-top][n.x+1] = '─', '─'
			}
		}
		head := '●'
		if n.duration >= 8 {
			head = '○'
		}
		rows[n.y-top][n.x] = head
		if dotted {
			rows[n.y-top][n.x+1] = '·'
		}
		if n.duration < 16 {
			direction := -1
			if n.y <= 4 {
				direction = 1
			}
			for d := 1; d <= 3; d++ {
				rows[n.y-top+d*direction][n.x] = '│'
			}
			if n.duration < 4 {
				rows[n.y-top+3*direction][n.x+1] = '╲'
				if n.duration == 1 {
					rows[n.y-top+2*direction][n.x+1] = '╲'
				}
			}
		}
		sharp := strings.Contains(notes[(n.midi+3)%12], "#")
		if sharp != accidentals[n.y] {
			mark := '♮'
			if sharp {
				mark = '♯'
			}
			rows[n.y-top][n.x-1] = mark
			accidentals[n.y] = sharp
		}
		if n.continuation {
			rows[n.y-top+1][n.x-1] = '⌒'
		}
	}
	lines := make([]string, len(rows)+1)
	for i, row := range rows {
		lines[i] = string(row)
	}
	lines[len(rows)] = strings.TrimRight(string(labels), " ")
	return strings.Join(lines, "\n")
}
