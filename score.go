package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Catalog scores use scientific pitch names. A bare pitch is a quarter note,
// /n gives its length in sixteenths, and R is a rest.
func score(title string, bpm, numerator, denominator, pickup int, notation string) melody {
	t := melody{title: title, bpm: bpm, beatsPerBar: numerator, beatUnit: denominator, pickup: pickup}
	for _, token := range strings.Fields(notation) {
		name, length, specified := strings.Cut(token, "/")
		duration := 4
		if specified {
			n, err := strconv.Atoi(length)
			if err != nil || n <= 0 {
				panic(fmt.Sprintf("%s: invalid duration in %q", title, token))
			}
			duration = n
		}
		if name == "R" && len(t.notes) > 0 {
			t.notes[len(t.notes)-1].rest += duration
			continue
		}
		if len(name) < 2 || len(name) > 3 || !strings.ContainsRune("ABCDEFG", rune(name[0])) {
			panic(fmt.Sprintf("%s: invalid pitch %q", title, name))
		}
		octave := name[len(name)-1]
		if octave < '0' || octave > '9' || (len(name) == 3 && name[1] != '#') {
			panic(fmt.Sprintf("%s: invalid pitch %q", title, name))
		}
		// pitchClass counts from A, MIDI octaves count from C.
		midi := 12*(int(octave-'0')+1) + (pitchClass(name[:len(name)-1])+9)%12
		t.notes = append(t.notes, scoreNote{midi: midi, duration: duration})
	}
	return t
}
