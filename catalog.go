package main

// Single-voice practice scores. Durations and pickup lengths are in sixteenths.
// Songbook: Benjamin Bloomfield, Songs from the Public Domain (soprano lines, transposed).
// https://github.com/bbloomf/lilypond-songs
// Open Hymnal: November 2026 edition, melody voice (transposed). https://openhymnal.org/
// MIDI Player Online: opening themes adapted from https://midiplayeronline.com/songs/public-domain/
var melodies = []melody{
	// Practice arrangements
	score("Twinkle, Twinkle, Little Star", 120, 4, 4, 0,
		`C4 C4 G4 G4 A4 A4 G4/8 F4 F4 E4 E4 D4 D4 C4/8
		 G4 G4 F4 F4 E4 E4 D4/8 G4 G4 F4 F4 E4 E4 D4/8
		 C4 C4 G4 G4 A4 A4 G4/8 F4 F4 E4 E4 D4 D4 C4/8`),
	// Open Hymnal
	score("A Mighty Fortress Is Our God", 110, 4, 4, 4,
		`C5 C5 C5 G4/2 A4/2 B4 C5/2 B4/2 A4 G4 C5 B4 A4 G4 A4
		 F4/2 E4/2 D4 C4 C5 C5 C5 G4/2 A4/2 B4 C5/2 B4/2 A4 G4 C5 B4 A4 G4 A4
		 F4/2 E4/2 D4 C4 C4 E4 G4 A4 F#4 G4 C4 G4 G4 A4 B4 C5 B4
		 C5 B4 A4 A4 G4 A4 A4 G4 A4 F4 E4 C5 B4 A4 G4 A4
		 F4/2 E4/2 D4 C4`),
	// Songbook
	score("Abide with Me", 90, 4, 4, 0,
		`E4/8 E4 D4 C4/8 G4/8 A4 G4 G4 F4 E4/16
		 E4/8 F4 G4 A4/8 G4/8 F4 D4 E4 F#4 G4/16
		 E4/8 E4 D4 C4/8 G4/8 G4 F4 F4 E4 D4/16
		 D4/8 E4 F4 E4 D4 C4 F4 E4/8 D4/8 C4/16`),
	// Practice arrangements
	score("Alouette (theme)", 100, 4, 4, 0,
		`C4/6 D4/2 E4 E4 D4/2 C4/2 D4/2 E4/2 C4 G3 C4/6 D4/2 E4 E4 D4/2 C4/2 D4/2 E4/2 C4/8`),
	// Open Hymnal
	score("Amazing Grace", 100, 3, 4, 4,
		`G4 C5/8 E5/2 C5/2 E5/8 D5 C5/8 A4
		 G4/8 G4 C5/8 E5/2 C5/2 E5/8 D5 G5/20
		 E5 G5/6 E5/2 G5/2 E5/2 C5/8 G4 A4/6 C5/2 C5/2 A4/2
		 G4/8 G4 C5/8 E5/2 C5/2 E5/8 D5 C5/20`),
	// Songbook
	score("America the Beautiful", 90, 4, 4, 4,
		`G4 G4/6 E4/2 E4 G4 G4/6 D4/2 D4 E4 F4 G4 A4 B4
		 G4/12 G4 G4/6 E4/2 E4 G4 G4/6 D4/2 D4 D5 C#5 D5 E5 A4
		 D5/12 G4 E5/6 E5/2 D5 C5 C5/6 B4/2 B4 C5 D5 B4 A4 G4
		 C5/12 C5 C5/6 A4/2 A4 C5 C5/6 G4/2 G4 G4 A4 C5 G4 D5
		 C5/12`),
	// Songbook
	score("Angel Band", 104, 6, 8, 2,
		`G4/2 G4 G4/2 G4 G4/2 A4 C5/2 C5 A4/2 G4 C5/2 E5 D5/2
		 C5/10 G4/2 G4 G4/2 G4 G4/2 A4 C5/2 C5 A4/2 G4 C5/2 E5 D5/2
		 C5/10 R/2 D5/6 D5/6 E5 D5/2 C5/6 D5/6 D5 C5/2
		 E5 D5/2 C5 C5/2 A4/2 C5/2 C5/2 D5/2 C5/2 A4/2 G4 E4/2 G4 G4/2 C5 C5/2 D5 C5/2
		 E5 D5/2 C5 C5/2 A4/2 C5/2 C5/2 D5/2 C5/2 A4/2 G4 E4/2 G4 G4/2 C5 C5/2 E5 D5/2
		 C5/10`),
	// Open Hymnal
	score("Angels from the Realms of Glory", 100, 4, 4, 8,
		`G4 E4 C5 G4 E5/6 D5/2 C5 G4 A4 A4 G4 C5 G4 F4
		 E4/8 G4 E4 C5 G4 E5/6 D5/2 C5 B4 C5 B4 A4 B4/2 C5/2 B4 A4
		 G4/8 D5/6 D5/2 B4 G4 E5/6 D5/2 C5 A4 F5 E5 D5 C5 C5 B4
		 C5/8`),
	// Open Hymnal
	score("Angels We Have Heard on High", 130, 4, 4, 0,
		`E4 E4 E4 G4 G4/6 F4/2 E4/8 E4 D4 E4 G4 E4/6 D4/2 C4/8
		 E4 E4 E4 G4 G4/6 F4/2 E4/8 E4 D4 E4 G4 E4/6 D4/2 C4/8
		 G4/8 A4/2 G4/2 F4/2 E4/2 F4/8 G4/2 F4/2 E4/2 D4/2 E4/8 F4/2 E4/2 D4/2 C4/2 D4/6 G3/2 G3/8
		 C4 D4 E4 F4 E4/8 D4 R G4/8 A4/2 G4/2 F4/2 E4/2 F4/8 G4/2 F4/2 E4/2 D4/2
		 E4/8 F4/2 E4/2 D4/2 C4/2 D4/6 G3/2 G3/8 C4 D4 E4 F4 E4/8 D4/8
		 C4/16`),
	// Practice arrangements
	score("Au Clair de la Lune", 100, 4, 4, 0,
		`C4 C4 C4 D4 E4/8 D4/8 C4 E4 D4 D4 C4/16
		 C4 C4 C4 D4 E4/8 D4/8 C4 E4 D4 D4 C4/16
		 D4 D4 D4 D4 A3/8 A3/8 D4 C4 B3 A3 G3/16
		 C4 C4 C4 D4 E4/8 D4/8 C4 E4 D4 D4 C4/16`),
	// Songbook
	score("Auld Lang Syne", 90, 2, 4, 2,
		`G4/2 C5/3 C5/1 C5/2 E5/2 D5/3 C5/1 D5/2 E5/2 C5/3 C5/1 E5/2 G5/2
		 A5/6 A5/2 G5/3 E5/1 E5/2 C5/2 D5/3 C5/1 D5/2 E5/2 C5/3 A4/1 A4/2 G4/2
		 C5 R/2 A5/2 G5/3 E5/1 E5/2 C5/2 D5/3 C5/1 D5/2 R/1 E5/1 E5/3 C5/1 E5/3 G5/1
		 A5/6 A5/2 G5/3 E5/1 E5/2 C5/2 D5/3 C5/1 D5/2 E5/2 C5/3 A4/1 A4/2 G4/2
		 C5 R/2`),
	// Songbook
	score("Aura Lee", 104, 4, 4, 0,
		`G4 C5 B4 C5 D5 A4 D5/8 C5 B4 A4 B4 C5/16
		 G4 C5 B4 C5 D5 A4 D5/8 C5 B4 A4 B4 C5/16
		 E5/6 E5/2 E5/8 E5/6 E5/2 E5/8 E5 D5 C5 D5 E5/8 R/8
		 E5 E5 F5/6 E5/2 D5 A4 D5/6 C5/2 C5 B4 A4 B4 C5/16`),
	// Songbook
	score("Be Still, My Soul", 90, 4, 4, 12,
		`E4 D4 E4 F4/12 E4 D4 E4 C4/6 D4/2 D4 E4/16
		 E4 D4 E4 F4/12 E4 D4 E4 C4/6 D4/2 E4/20
		 G4 G4 G4 A4/12 E4 E4 G4 G4/6 D4/2 D4 F4/16
		 F4 E4 D4 E4/12 C4 C4 D4 D4/6 E4/2 E4/20
		 G4 G4 G4 A4/12 E4 E4 G4 G4/6 D4/2 D4 F4/16
		 F4 E4 D4 E4/12 C4 C4 D4 D4/6 C4/2 C4/20`),
	// Open Hymnal
	score("Be Thou My Vision", 100, 3, 4, 0,
		`C4 C4 D4/2 C4/2 A3 G3 G3/2 A3/2 C4 C4 D4 E4/12
		 D4 D4 D4 D4 E4 G4 A4 G4 E4 G4/12
		 A4 A4/2 B4/2 C5/2 B4/2 A4 G4 E4 G4 C4 B3 A3/8 G3
		 C4 E4 G4 A4/2 G4/2 E4 C4/2 E4/2 D4 C4 C4 C4/12`),
	// Songbook
	score("Beautiful Dreamer", 104, 9, 8, 0,
		`C5/2 B4/2 C5/2 G4/6 E4/6 D4/2 C#4/2 D4/2 A4/12 G4/2 B4/2 A4/2 A4/2 G4/2 F4/2 F4/2 E4/2 D4/2 E4/18
		 C5/2 B4/2 C5/2 G4/6 E4/6 D4/2 C#4/2 D4/2 A4/12 G4/2 B4/2 A4/2 A4/2 G4/2 F4/2 F4/2 E4/2 D4/2 C4/18
		 G4/2 F4/2 D4/2 B3/6 A4/6 A4/2 G4/2 E4/2 C4/12 C5/2 B4/2 C5/2 A4/6 D5 C5/2 B4/2 C5/2 A4/2 G4/12
		 C5/2 B4/2 C5/2 G4/6 E4/6 D4/2 C#4/2 D4/2 A4/12 G4/2 B4/2 A4/2 A4/2 G4/2 F4/2 F4/2 E4/2 D4/2 E4/18
		 A4/2 B4/2 C5/2 C5/2 G4/2 E4/2 F4/2 E4/2 D4/2 C4/18`),
	// Songbook
	score("Bonnie Dundee", 90, 6, 8, 2,
		`E4/1 F4/1 G4/3 A4/1 G4/2 G4/2 A4/2 G4/2 C5/2 B4/2 A4/2 G4 G4/1 F4/1 E4/2 G4/2 C4/2 E4/2 G4/2 C4/2
		 D4/3 D4/1 D4/2 D4 E4/1 F4/1 G4/3 A4/1 G4/2 G4/2 A4/2 G4/2 C5/2 B4/2 A4/2 G4 G4/1 F4/1 E4/2 G4/2 G3/2 D4/1 G4/3 G3/2
		 C4/1 C4/3 C4/2 C4 G3/2 C4/1 C4/3 C4/2 C4/2 F4/2 E4/2 D4/1 G3/3 G3/2 G3 G3/2 D4/1 D4/3 D4/2 D4/2 E4/2 F4/2
		 F4/2 E4/2 E4/2 E4 C4/1 D4/1 E4/3 D4/1 E4/2 F4/3 E4/1 F4/2 G4/3 F4/1 G4/2 A4 G4/1 F4/1 E4/2 G4/2 G3/2 D4/1 G4/3 G3/2
		 C4/1 C4/3 C4/2 C4`),
	// Practice arrangements
	score("Brahms’ Lullaby (theme)", 84, 3, 4, 4,
		`E4/2 E4/2 G4/6 E4/2 E4 G4/8 E4/2 G4/2 C5 B4 A4
		 A4/8 G4/2 D4/2 E4 F4 D4 D4/8 E4/2 F4/2 G4 E4 C4
		 G4/8`),
	// Practice arrangements
	score("Camptown Races", 110, 4, 4, 0,
		`G4/2 G4/2 E4/2 G4/2 A4/2 G4/2 E4 E4 D4 E4 D4 G4/2 G4/2 E4/2 G4/2 A4/2 G4/2 E4 D4 F4 E4/2 D4/2 C4
		 C4 C4 E4 G4 C5/12 A4 G4/2 G4/2 E4/2 G4/2 A4/2 G4/2 E4 D4 F4 E4/2 D4/2 C4`),
	// MIDI Player Online
	score("Canon in D (opening theme)", 100, 4, 4, 0,
		`F#5/8 E5/8 D5/8 C#5/8 B4/8 A4/8 B4/8 C#5/8
		 D5/8 C#5/8 B4/8 A4/8 G4/8 F#4/8 G4/8 E4/8`),
	// Songbook
	score("Darling Nelly Gray", 90, 4, 4, 4,
		`E4/3 F4/1 G4/2 G4/2 G4/2 A4/2 G4/2 E4/2 D4/2 C4/2 F4/2 G4/2 A4/2 B4/2 C5 B4/2 A4/2 G4 G4/2 G4/2 A4/2 G4/2 E4/2 C4/2
		 B3/2 D4/2 R R R/2 E4/1 F4/1 G4/2 G4/2 G4/2 A4/2 G4/2 E4/2 D4/2 C4/2 F4/2 G4/2 A4/2 B4/2 C5 B4/2 A4/2 G4 E4/2 G4/2 G4/2 F4/2 D4/2 B3/2
		 C4/8 R D4/3 E4/1 F4/2 F4/2 F4/2 F4/2 F4 G4/2 F4/2 F4/2 E4/2 E4/2 E4/2 E4 E4/2 F4/2 G4/2 G4/2 G4/2 G4/2 A4/2 G4/2 E4/2 C4/2
		 D4/12 R/2 E4/1 F4/1 G4/2 G4/2 G4/2 A4/2 G4/2 E4/2 D4/2 C4/2 F4/2 G4/2 A4/2 B4/2 C5 B4/2 A4/2 G4 E4/2 G4/2 G4/2 F4/2 D4/2 B3/2
		 C4/12`),
	// Practice arrangements
	score("Deck the Halls", 116, 4, 4, 0,
		`G4/6 F4/2 E4 D4 C4 D4 E4 C4 D4/2 E4/2 F4/2 D4/2 E4/6 D4/2 C4 B3 C4/8
		 G4/6 F4/2 E4 D4 C4 D4 E4 C4 D4/2 E4/2 F4/2 D4/2 E4/6 D4/2 C4 B3 C4/8
		 D4/6 E4/2 F4 D4 E4/6 F4/2 G4 D4 E4/2 F4/2 G4 A4/2 B4/2 C5 B4 A4 G4/8
		 G4/6 F4/2 E4 D4 C4 D4 E4 C4 A4/2 A4/2 A4/2 A4/2 G4/6 F4/2 E4 D4 C4/8`),
	// Songbook
	score("Down Among the Dead Men", 90, 4, 4, 4,
		`E4/2 E4/2 A4/6 G#4/2 A4/6 E4/2 F4 D4 E4/6 E4/2 F4/6 E4/2 D4 C4
		 G4 G3 C4 E4 A4/6 G#4/2 A4 E4 F4 E4/2 D4/2 E4/6 E4/2 F4/6 E4/2 D4 C4
		 G4 G3 C4/6 E4/2 A4/6 G#4/2 A4 B4 C5/6 B4/2 C5/8 C4/2 D4/2 E4/2 F4/2 G4 G4
		 D4/2 E4/2 F4/2 G4/2 A4 A4 A4/8 G4/8 F4/8 E4/8 C5/2 B4/2 A4/2 G#4/2 A4 D4
		 E4 E4 A3`),
	// Songbook
	score("Drink to me only with Thine Eyes", 80, 6, 8, 0,
		`E4/2 E4/2 E4/2 F4 F4/2 G4/2 F4/2 E4/2 D4/2 E4/2 F4/2 G4/2 C4/2 F4/2 E4 D4/2 C4/10 R/2
		 E4/2 E4/2 E4/2 F4 F4/2 G4/2 F4/2 E4/2 D4/2 E4/2 F4/2 G4/2 C4/2 F4/2 E4 D4/2 C4/10 G4/2
		 G4/2 E4/2 G4/2 C5 G4/2 G4/2 E4/2 G4/2 G4 G4/2 A4 G4/2 G4/2 F4/2 E4/2 E4/6 D4 R/2
		 E4/2 E4/2 E4/2 F4 F4/2 G4/2 F4/2 E4/2 D4/2 E4/2 F4/2 G4/2 C4/2 F4/2 E4 D4/2 C4/10 R/2`),
	// Songbook
	score("Ein Prosit", 105, 4, 4, 4,
		`D4 B4/8 G4 G4 G4/8 E4 A4/3 A4/1 G4/8 A4/8
		 B4/12 D4 B4/8 G4 G4 G4 C5 B4 A4/3 A4/1 D5/8 F#4/8
		 G4/12`),
	// Songbook
	score("For He’s a Jolly Good Fellow", 150, 6, 8, 2,
		`C4/1 D4/1 E4 E4/2 E4/2 D4/2 E4/2 F4/6 E4 E4/2 D4 D4/2 D4/2 C4/2 D4/2
		 E4/6 C4 C4/1 D4/1 E4 E4/2 E4/2 D4/2 E4/2 F4 G4/2 A4 A4/2 G4 G4/2 F4 D4/2
		 C4/10 E4/1 F4/1 G4 G4/2 A4 A4/2 G4/10 E4/1 F4/1 G4 G4/2 A4 A4/2
		 G4/10 C4/1 D4/1 E4 E4/2 E4/2 D4/2 E4/2 F4/6 E4 E4/2 D4 D4/2 D4/2 C4/2 D4/2
		 E4/6 C4 C4/1 D4/1 E4 E4/2 E4/2 D4/2 E4/2 F4 G4/2 A4 A4/2 G4 G4/2 F4 D4/2
		 C4/10`),
	// Practice arrangements
	score("Frère Jacques", 112, 4, 4, 0,
		`C4 D4 E4 C4 C4 D4 E4 C4 E4 F4 G4/8 E4 F4 G4/8
		 G4/2 A4/2 G4/2 F4/2 E4 C4 G4/2 A4/2 G4/2 F4/2 E4 C4 C4 G3 C4/8 C4 G3 C4/8`),
	// Practice arrangements
	score("Für Elise (opening theme)", 88, 3, 8, 2,
		`E5/1 D#5/1 E5/1 D#5/1 E5/1 B4/1 D5/1 C5/1 A4/2 R/1 C4/1 E4/1 A4/1 B4/2 R/1 E4/1 G#4/1 B4/1
		 C5/2 R/1 E4/1 E5/1 D#5/1 E5/1 D#5/1 E5/1 B4/1 D5/1 C5/1 A4/2 R/1 C4/1 E4/1 A4/1 B4/2 R/1 E4/1 C5/1 B4/1
		 A4/4`),
	// Songbook
	score("Gaudeamus Igitur", 90, 3, 4, 0,
		`C5/3 G4/1 G4 C5 A4/3 A4/1 A4/8 B4/3 C5/1 D5 B4 C5/2 E5/2 C5/8
		 C5/3 G4/1 G4 C5 A4/3 A4/1 A4/8 B4/3 C5/1 D5 B4 C5/2 E5/2 C5/8
		 B4/3 C5/1 D5 D5 E5/2 C5/2 D5/8 B4/3 C5/1 D5 D5 E5/2 C5/2 D5/8
		 C5/3 B4/1 A4/2 F5/2 E5/2 D5/2 E5 D5 C5 C5/3 B4/1 A4/2 F5/2 E5/2 D5/2 C5 B4 C5`),
	// Songbook
	score("Glorious Things of Thee Are Spoken", 100, 4, 4, 0,
		`C4/6 D4/2 E4 D4 F4 E4 D4/2 B3/2 C4 A4 G4 F4 E4 D4 E4/2 C4/2 G4/8
		 C4/6 D4/2 E4 D4 F4 E4 D4/2 B3/2 C4 A4 G4 F4 E4 D4 E4/2 C4/2 G4/8
		 D4 E4 D4/2 B3/2 G3 F4 E4 D4/2 B3/2 G3 G4 F4 E4/6 E4/2 F#4/6 F#4/2 G4/8
		 C5/6 B4/2 B4/2 A4/2 G4 A4/6 G4/2 G4/2 F4/2 E4 D4 E4/2 F4/2 G4/2 A4/2 F4/2 D4/2 C4 E4/2 D4/2 C4/8
		 C5/6 B4/2 B4/2 A4/2 G4 A4/6 G4/2 G4/2 F4/2 E4 D4 E4/2 F4/2 G4/2 A4/2 F4/2 D4/2 C4 E4/2 D4/2 C4/8`),
	// Open Hymnal
	score("God Rest Ye Merry, Gentlemen", 160, 4, 4, 4,
		`A4 A4 E5 E5 D5 C5 B4 A4 G4 A4 B4 C5 D5
		 E5/12 A4 A4 E5 E5 D5 C5 B4 A4 G4 A4 B4 C5 D5
		 E5/8 R E5 F5 D5 E5 F5 G5 A5 E5 D5 C5 A4 B4 C5
		 D5/8 C5 D5 E5/8 F5 E5 E5 D5 C5 B4 A4/8 C5/2 B4/2 A4
		 D5/8 C5 D5 E5 F5 G5 A5 E5 D5 C5 B4 A4/12`),
	// Practice arrangements
	score("Good King Wenceslas (theme)", 116, 4, 4, 0,
		`C4 C4 C4 D4 C4 C4 G3/8 A3 G3 A3 B3 C4/8 C4/8
		 C4 C4 C4 D4 C4 C4 G3/8 A3 G3 A3 B3 C4/8 C4/8
		 G4 F4 E4 D4 E4 D4 C4/8 A3 G3 A3 B3 C4/8 C4/8`),
	// Songbook
	score("Good Night Ladies", 180, 4, 4, 0,
		`E5/8 C5/8 G4 C5/8 R E5/8 C5/8 D5 D5/8 R
		 E5/8 C5/8 F5 F5/8 F5 E5/2 E5 E5/2 D5 D5 C5/12 R`),
	// Open Hymnal
	score("Greensleeves (verse)", 80, 6, 8, 2,
		`D4/2 F4 G4/2 A4/3 A#4/1 A4/2 G4 E4/2 C4/3 D4/1 E4/2 F4 D4/2 D4/3 C#4/1 D4/2
		 E4/6 A3 D4/2 F4 G4/2 A4/3 A#4/1 A4/2 G4 E4/2 C4/3 D4/1 E4/2 F4/3 E4/1 D4/2 C#4/3 B3/1 C#4/2
		 D4/6 D4/6`),
	// Practice arrangements
	score("Happy Birthday to You", 108, 3, 4, 4,
		`G3/3 G3/1 A3 G3 C4 B3/8 G3/3 G3/1 A3 G3 D4
		 C4/8 G3/3 G3/1 G4 E4 C4 B3 A3 F4/3 F4/1 E4 C4 D4
		 C4/8`),
	// Songbook
	score("Hard Times Come Again No More", 85, 4, 4, 4,
		`C4/2 D4/2 E4 E4/2 E4/2 E4/2 G4 E4/2 D4/2 C4/2 C4/2 D4/2 E4 A4/3 G4/1 G4 E4 E4/2 C4/2 D4/3 D4/1
		 C4/8 R C4/2 D4/2 E4 E4/2 E4/2 E4/2 G4 E4/2 D4/2 C4/2 C4/2 D4/2 E4 A4 G4 E4 E4/2 C4/2 D4/3 D4/1
		 C4/8 R E4/2 F4/2 G4 R/2 G4/2 G4 F#4/2 G4/2 A4/8 G4 R C5 G4 A4 G4
		 E4/2 E4/2 D4/2 C4/2 D4 C4/2 D4/2 E4 E4/2 E4/2 E4/2 G4 E4/2 D4/2 C4/2 C4/2 D4/2 E4 A4 G4 E4 E4/2 C4/2 D4/3 D4/1
		 C4/8 R`),
	// Open Hymnal
	score("Hark! The Herald Angels Sing", 100, 4, 4, 0,
		`G3 C4 C4/6 B3/2 C4 E4 E4 D4 G4 G4 G4/6 F4/2 E4 D4 E4/8
		 G3 C4 C4/6 B3/2 C4 E4 E4 D4 G4 D4 D4/6 B3/2 B3 A3 G3/8
		 G4 G4 G4 C4 F4 E4 E4 D4 G4 G4 G4 C4 F4 E4 E4 D4
		 A4 A4 A4 G4 F4 E4 F4/8 D4 E4/2 F4/2 G4/6 C4/2 C4 D4 E4/8
		 A4/6 A4/2 A4 G4 F4 E4 F4/8 D4 E4/2 F4/2 G4/6 C4/2 C4 D4 C4/8`),
	// Open Hymnal
	score("Holy, Holy, Holy", 110, 4, 4, 0,
		`C4 C4 E4 E4 G4/8 G4/8 A4/8 A4 A4 G4/8 E4/8
		 G4/6 G4/2 G4 G4 C5/8 B4 G4 D4 G4 A4/6 G4/2 G4/16
		 C4 C4 E4 E4 G4/8 G4/8 A4/6 A4/2 A4 A4 G4/8 G4/8
		 C5/8 G4 G4 A4/8 E4/8 F4 D4 D4/6 C4/2 C4/16`),
	// Songbook
	score("Home Sweet Home", 115, 4, 4, 4,
		`C4/2 D4/2 E4/6 F4/2 F4 A4 G4/6 E4/2 E4 G4 F4/6 E4/2 F4 D4
		 E4/8 R C4/2 D4/2 E4/6 F4/2 F4 A4 G4/8 E4 G4 F4/6 E4/2 F4 D4
		 C4/8 R G4 C5/6 B4/2 A4/6 G4/2 G4/8 E4 G4 F4/6 E4/2 F4 D4
		 E4/8 R G4 C5/6 B4/2 A4/6 G4/2 G4/8 E4 G4 G4 F4/8 D4
		 C4/12 R G4/16 F4/8 D4/8 C4 R D4 R
		 E4/8 R G4 C5/6 B4/2 A4/6 G4/2 G4/8 E4 G4 F4/6 E4/2 F4 D4
		 C4/8 R`),
	// Practice arrangements
	score("Hot Cross Buns", 104, 4, 4, 0,
		`E4 D4 C4/8 E4 D4 C4/8 C4/2 C4/2 C4/2 C4/2 D4/2 D4/2 D4/2 D4/2 E4 D4 C4/8`),
	// Songbook
	score("How Lovely Is the Evening", 200, 3, 4, 0,
		`C4/8 D4 E4/8 C4 F4/8 E4 E4 D4 C4
		 F4/8 E4 E4 D4 C4`),
	// Practice arrangements
	score("In the Hall of the Mountain King (theme)", 112, 4, 4, 0,
		`E4/2 F#4/2 G4/2 A4/2 B4/2 G4/2 B4 A#4/2 F#4/2 A#4 A4/2 F4/2 A4 E4/2 F#4/2 G4/2 A4/2 B4/2 G4/2 B4 E5/2 D5/2 B4/2 G4/2 B4 D5`),
	// Open Hymnal
	score("It Came Upon the Midnight Clear", 60, 6, 8, 2,
		`G4/2 E5 B4/2 D5/2 C5/2 A4/2 G4 A4/2 G4 G4/2 A4/2 B4/2 C5/2 C5/2 D5/2 E5/2
		 D5/10 G4/2 E5 B4/2 D5/2 C5/2 A4/2 G4 A4/2 G4 G4/2 A4 A4/2 B4/2 A4/2 G4/2
		 C5/10 E5/2 E5 E4/2 E4/2 F#4/2 G#4/2 A4 B4/2 C5 E5/2 D5/2 C5/2 B4/2 A4/2 B4/2 A4/2
		 G4/10 G4/2 E5 B4/2 D5/2 C5/2 A4/2 G4 A4/2 G4 G4/2 A4 A4/2 B4/2 A4/2 G4/2
		 C5/10`),
	// Open Hymnal
	score("Jesus Christ Is Risen Today", 120, 4, 4, 0,
		`C4 E4 G4 C4 F4 A4 A4 G4 E4/2 F4/2 G4/2 C4/2 F4 E4/2 F4/2 E4 D4 C4/8
		 F4 G4 A4 G4 F4 E4 E4 D4 E4/2 F4/2 G4/2 C4/2 F4 E4/2 F4/2 E4 D4 C4/8
		 B4 C5 D5 G4 C5 D5 E5/8 B4/2 C5/2 D5/2 G4/2 C5 B4/2 C5/2 B4 A4 G4/8
		 G4/2 A4/2 B4/2 G4/2 C5 E4 F4 A4 A4 G4 C5/2 B4/2 C5/2 G4/2 A4/2 B4/2 C5/2 D5/2 C5 B4 C5/8`),
	// Practice arrangements
	score("Jingle Bells", 120, 4, 4, 0,
		`E4 E4 E4/8 E4 E4 E4/8 E4 G4 C4 D4 E4/16
		 F4 F4 F4 F4 F4 E4 E4 E4/2 E4/2 E4 D4 D4 E4 D4/8 G4/8
		 E4 E4 E4/8 E4 E4 E4/8 E4 G4 C4 D4 E4/16
		 F4 F4 F4 F4 F4 E4 E4 E4/2 E4/2 G4 G4 F4 D4 C4/16`),
	// Songbook
	score("John Anderson, my jo", 130, 4, 4, 4,
		`D4/2 C4/2 A3 D4 D4 E4 F4/8 F4 G4/2 F4/2 E4/6 D4/2 C4 B3
		 C4/8 R D4/2 C4/2 A3 D4 D4 E4 F4/8 F4 G4 A4/6 G4/2 F4 G4
		 A4/8 R C5 A4/6 G4/2 F4 A4 C5/8 A4 A4 G4/6 F4/2 E4 F4
		 G4/8 R F4/2 G4/2 A4 F4 G4 E4 F4 D4 A4 D4/2 C4/2 A3 D4 D4 C4
		 D4/12 D4/2 C4/2 A3 D4 D4 E4 F4/8 F4 G4/2 F4/2 E4/6 D4/2 C4 B3
		 C4/2 C4/6 R D4/2 C4/2 A3 D4 D4 E4 F4/8 F4 G4 A4/6 G4/2 F4 G4
		 A4/2 A4/6 R C5 A4/6 G4/2 F4 A4 C5/8 A4 A4 G4/6 F4/2 E4 F4
		 G4/8 R F4/2 G4/2 A4 F4 G4 E4 F4 D4 A4 D4/2 C4/2 A3 D4 D4 C4
		 D4/12`),
	// Open Hymnal
	score("Joy to the World", 80, 2, 4, 0,
		`C5 B4/3 A4/1 G4/6 F4/2 E4 D4 C4/6 G4/2
		 A4/6 A4/2 B4/6 B4/2 C5/6 C5/2 C5/2 B4/2 A4/2 G4/2
		 G4/3 F4/1 E4/2 C5/2 C5/2 B4/2 A4/2 G4/2 G4/3 F4/1 E4/2 E4/2 E4/2 E4/2 E4/2 E4/1 F4/1
		 G4/6 F4/1 E4/1 D4/2 D4/2 D4/2 D4/1 E4/1 F4/6 E4/1 D4/1 C4/2 C5 A4/2
		 G4/3 F4/1 E4/2 F4/2 E4 D4 C4/8`),
	// Practice arrangements
	score("Lightly Row", 110, 4, 4, 0,
		`G4 E4 E4/8 F4 D4 D4/8 C4 D4 E4 F4 G4 G4 G4/8
		 G4 E4 E4 E4 F4 D4 D4 D4 C4 E4 G4 G4 E4 E4 E4/8
		 D4 D4 D4 D4 D4 E4 F4/8 E4 E4 E4 E4 E4 F4 G4/8
		 G4 E4 E4 E4 F4 D4 D4 D4 C4 E4 G4 G4 C4/16`),
	// Open Hymnal
	score("Lo, How a Rose E’er Blooming", 100, 4, 4, 8,
		`G4/8 G4 G4 A4 G4 G4/8 E4/8 F4/8 E4 D4/8
		 C4/8 B3 C4/12 G4/8 G4 G4 A4 G4 G4/8 E4/8
		 F4/8 E4 D4/8 C4/8 B3 C4/12 E4 D4 B3 C4
		 A3 G3/12 G4 G4 G4 A4 G4 G4/8 E4/8 F4/8 E4
		 D4/8 C4/8 B3 C4/12`),
	// Songbook
	score("Loch Lomond", 75, 4, 4, 4,
		`G3/2 B3/2 C4 C4/2 D4/2 E4 D4/3 C4/1 D4 D4/2 C4/2 A3 G3/2 B3/2 C4 C4 C4 E4/2 G4/2
		 A4/8 G4 G4 A4 A4/2 G4/2 E4/6 G4/2 F4/2 E4/2 D4/2 C4/2 A3 G3/2 B3/2 C4 E4/1 G4/3 A4 G4/2 E4/2
		 D4/8 C4 G3 C4 C4/2 D4/2 E4 E4/2 D4/2 C4 C4/2 A3/2 G3 G3/2 B3/2 C4 C4/2 C4/2 C4 E4/2 G4/2
		 A4/8 G4 G4 A4 A4/2 G4/2 E4 E4/2 G4/2 F4/2 E4/2 D4/2 C4/2 A3 G3/2 B3/2 C4/1 C4/3 E4/1 G4/3 A4 G4/2 E4/2
		 D4/8 C4/12`),
	// Practice arrangements
	score("London Bridge Is Falling Down", 110, 4, 4, 0,
		`G4/6 A4/2 G4 F4 E4 F4 G4/8 D4 E4 F4/8 E4 F4 G4/8
		 G4/6 A4/2 G4 F4 E4 F4 G4/8 D4/8 G4/8 E4 C4/12`),
	// Songbook
	score("Long, Long Ago", 90, 4, 4, 0,
		`C4 C4/2 D4/2 E4 E4/2 F4/2 G4 A4/2 G4/2 E4 R G4 F4/2 E4/2 D4 R F4 E4/2 D4/2 C4 R
		 C4 C4/2 D4/2 E4 E4/2 F4/2 G4 A4/2 G4/2 E4 R G4 F4/2 E4/2 D4 E4/3 D4/1 C4/8 R/8
		 G4 F4/2 E4/2 D4 G3/2 G3/2 F4 E4/2 D4/2 C4 R G4 F4/2 E4/2 D4 G3/2 G3/2 F4 E4/2 D4/2 C4 R
		 C4 C4/2 D4/2 E4 E4/2 F4/2 G4 A4/2 G4/2 E4 R G4 F4/2 E4/2 D4 E4/3 D4/1 C4/8 R/8`),
	// Songbook
	score("MacPherson’s Farewell", 90, 4, 4, 4,
		`G4 C5/6 D5/2 E5 D5/2 C5/2 D5/2 C5/2 D5/2 E5/2 D5 E5/2 D5/2 C5/6 D5/2 E5 D5/2 C5/2
		 A4/12 G4/2 A4/2 C5/6 D5/2 E5 D5/2 C5/2 D5/2 C5/2 D5/2 E5/2 D5 E5/2 D5/2 C5/6 E5/2 D5/2 C5/2 A4
		 G4/12 E5/2 F5/2 G5/6 E5/2 F5/2 E5/2 D5/2 C5/2 E5 D5 D5 E5/2 F5/2 G5/6 E5/2 F5/2 E5/2 D5/2 C5/2
		 A4/12 A5 G5/6 E5/2 F5/2 E5/2 D5/2 C5/2 E5 D5 D5 G4 C5/6 E5/2 D5/2 C5/2 A4
		 G4/12`),
	// Practice arrangements
	score("Mary Had a Little Lamb", 104, 4, 4, 0,
		`E4 D4 C4 D4 E4 E4 E4/8 D4 D4 D4/8 E4 G4 G4/8
		 E4 D4 C4 D4 E4 E4 E4 E4 D4 D4 E4 D4 C4/16`),
	// MIDI Player Online
	score("Minuet in G (opening theme)", 100, 3, 4, 0,
		`D5 G4/2 A4/2 B4/2 C5/2 D5 G4 G4 E5 C5/2 D5/2 E5/2 F#5/2 G5 G4 G4
		 C5 D5/2 C5/2 B4/2 A4/2 B4 C5/2 B4/2 A4/2 G4/2 F#4 G4/2 A4/2 B4/2 G4/2 A4/12`),
	// Practice arrangements
	score("Morning Mood (Peer Gynt) (theme)", 114, 6, 8, 0,
		`G4/2 E4/2 D4/2 C4/2 D4/2 E4/2 G4/2 E4/2 D4/2 C4/2 D4/1 E4/1 D4/2 G4/2 E4/2 G4/2 A4/2 E4/2 A4/2 G4/2 E4/2 D4/2 C4/6`),
	// Practice arrangements
	score("My Bonnie Lies over the Ocean", 120, 3, 4, 4,
		`G3 E4 D4 C4 D4 C4 A3 G3/8 G3
		 G3/8 G3 E4 D4 C4 C4 B3 C4 D4/12
		 R/8 G3 E4 D4 C4 D4 C4 A3 G3/8 G3
		 G3/8 G3 A3 C4 D4 E4 D4 C4 C4/8`),
	// Songbook
	score("Nearer, My God, to Thee", 90, 6, 4, 0,
		`E5/12 D5/8 C5 C5/8 A4 A4/12 G4/12 C5/8 E5 D5/20 R
		 E5/12 D5/8 C5 C5/8 A4 A4/12 G4/8 C5 B4/8 D5 C5/20 R
		 G5/12 A5/8 G5 G5/8 E5 G5/12 G5/12 A5/8 G5 G5/8 E5 D5/12
		 E5/12 D5/8 C5 C5/8 A4 A4/12 G4/8 C5 B4/8 D5 C5/20 R`),
	// Practice arrangements
	score("O Christmas Tree", 100, 3, 4, 4,
		`G3 C4/3 C4/1 C4 D4/3 E4/1 E4 E4 D4 E4 F4/8
		 B3 D4 C4/8 R/8 G3 C4/3 C4/1 C4 D4/3 E4/1 E4 E4
		 D4 E4 F4/8 B3 D4 C4/8`),
	// Open Hymnal
	score("O Come, O Come, Emmanuel", 130, 4, 4, 4,
		`A4 C5 E5 E5 E5 D5 F5 E5 D5 C5/12 D5
		 E5 C5 A4 C5 D5 B4 A4 G4 A4/12 D5 D5 A4 A4 B4
		 C5/8 B4 A4 G4/12 C5 D5 E5 E5 E5 D5 F5 E5 D5
		 C5/12 G5 G5/12 E5 E5/12 E5 D5 F5 E5 D5
		 C5/12 D5 E5 C5 A4 C5 D5 B4 A4 G4 A4/12`),
	// Open Hymnal
	score("O Little Town of Bethlehem", 100, 4, 4, 4,
		`E4 E4 E4 D#4 E4 G4 F4 A3 D4 C4 B3/2 C4/2 D4 G3
		 E4/12 E4 E4 E4 A4 G4 G4 F4 A3 D4 C4 B3/2 C4/2 E4 D4
		 C4/12 E4 E4 E4 D4 C4 B3/8 B3 B3 A3 B3 C4 D4
		 E4/12 E4 E4 E4 D#4 E4 G4 F4 A3 A4 G4 C4 E4/6 D4/2
		 C4/12`),
	// Open Hymnal
	score("O Sacred Head, Now Wounded", 100, 4, 4, 4,
		`E4 A4 G4 F4 E4 D4/8 E4 B4 C5 C5 B4/2 A4/2 B4
		 A4/12 E4 A4 G4 F4 E4 D4/8 E4 B4 C5 C5 B4/2 A4/2 B4
		 A4/12 C5 B4/2 A4/2 G4 A4 B4 C5/8 C5 G4 A4 G4 F4 F4
		 E4/12 C5 B4/2 C5/2 D5 C5 B4 A4/8 B4 E4 F4 E4 D4 G4
		 E4/12`),
	// Songbook
	score("Ode to Joy", 130, 4, 4, 0,
		`E4 E4 F4 G4 G4 F4 E4 D4 C4 C4 D4 E4 E4/6 D4/2 D4/8
		 E4 E4 F4 G4 G4 F4 E4 D4 C4 C4 D4 E4 D4/6 C4/2 C4/8
		 D4 D4 E4 C4 D4 E4/2 F4/2 E4 C4 D4 E4/2 F4/2 E4 D4 C4 D4 G3 E4/8
		 E4 F4 G4 G4 F4 E4 D4 C4 C4 D4 E4 D4/6 C4/2 C4/8`),
	// Practice arrangements
	score("Oh! Susanna (theme)", 108, 2, 4, 4,
		`C4/2 D4/2 E4 G4 G4/3 A4/1 G4/2 E4/2 C4 D4
		 E4 E4 D4 C4 D4/6 C4/2 A3/8
		 G3 C4/2 D4/2 E4 G4 G4/3 A4/1 G4/2 E4/2 C4 D4
		 E4 E4 D4 D4 C4/8`),
	// Open Hymnal
	score("Old Hundredth", 120, 4, 4, 8,
		`C5/8 C5 B4 A4 G4 C5/8 D5/8 E5/12 E5/8
		 E5 E5 D5 C5 F5/8 E5/8 D5/12 C5/8 D5 E5
		 D5 C5 A4/8 B4/8 C5/12 G5/8 E5 C5 D5 F5 E5/8
		 D5/8 C5/12`),
	// Practice arrangements
	score("Old MacDonald Had a Farm (refrain)", 112, 4, 4, 0,
		`C4 C4 C4 G3 A3 A3 G3/8 E4 E4 D4 D4 C4/12 R`),
	// Songbook
	score("Red River Valley", 90, 4, 4, 4,
		`G4/2 C5/2 E5 E5/2 D5/2 C5 D5/2 C5/2 A4/2 C5/6 R G4/2 C5/2 E5 C5/2 E5/2 G5 F5/2 E5/2
		 D5/12 G5/2 F5/2 E5 E5/2 D5/2 C5 D5/2 E5/2 G5/2 F5/6 R A4/2 G#4/2 G4 B4/2 C5/2 D5 E5/2 D5/2
		 C5/12 G4/2 C5/2 E5 E5/2 D5/2 C5 D5/2 C5/2 A4/2 C5/6 R G4/2 C5/2 E5 C5/2 E5/2 G5 F5/2 E5/2
		 D5/12 G5/2 F5/2 E5 E5/2 D5/2 C5 D5/2 E5/2 G5/2 F5/6 R A4/2 G#4/2 G4 B4/2 C5/2 D5 E5/2 D5/2
		 C5/12`),
	// Songbook
	score("Red Wing", 80, 2, 4, 2,
		`G3/2 C4/2 C4/1 B3/1 C4/2 E4/2 G4/6 C4/2 F4/2 F4/1 A4/1 C5/2 A4/2
		 G4/6 E4/2 F4/2 F4/1 E4/1 D4/2 F4/2 E4/2 E4/1 D4/1 C4/2 E4/2 D4/2 A3/2 B3/2 C4/2
		 D4/1 E4/1 D4/1 B3/1 G3/2 G3/2 C4/2 C4/1 B3/1 C4/2 E4/2 G4/6 C4/2 F4/2 F4/1 A4/1 C5/2 A4/2
		 G4/6 E4/2 F4/2 F4/1 E4/1 D4/2 F4/2 E4/2 E4/1 D4/1 C4/2 E4/2 D4/2 A3/2 B3/1 A3/1 G3/2
		 C4/2 R/2 C5/2 B4/2 A4 A4/3 G#4/1 A4/2 C5/2 B4/2 A4/2 G4 E4/6
		 G4/2 A4/2 G4/2 G4 D4/6 G4/2 A4/2 G4/2 G4 E4/8
		 C5/2 B4/2 A4 A4/3 G#4/1 A4/2 C5/2 B4/2 A4/2 G4 E4/6
		 G4/2 A4/2 G4/2 G4 D4/6 F4/2 E4/2 D4/2 C4/10
		 R/2 R/2`),
	// Songbook
	score("Rock of Ages", 90, 3, 4, 4,
		`G4/3 A4/1 G4 E4 C5/3 A4/1 G4/8 C5/3 D5/1 E5/6 D5/2 C5/2 B4/2
		 C5/8 B4/3 C5/1 D5/6 D5/2 B4/2 G4/2 C5/8 B4/3 C5/1 D5/6 D5/2 B4/2 G4/2
		 C5/8 G4/3 A4/1 G4 E4 C5/3 A4/1 G4/8 C5/3 D5/1 E5/6 D5/2 C5/2 B4/2
		 C5/8`),
	// Practice arrangements
	score("Row, Row, Row Your Boat", 144, 6, 8, 0,
		`C4/6 C4/6 C4 D4/2 E4/6 E4 D4/2 E4 F4/2 G4/12
		 C5/2 C5/2 C5/2 G4/2 G4/2 G4/2 E4/2 E4/2 E4/2 C4/2 C4/2 C4/2 G4 F4/2 E4 D4/2 C4/12`),
	// Songbook
	score("Rule Britannia", 180, 2, 2, 4,
		`G4 C5/8 C5/8 C5/2 D5/2 E5/2 F5/2 G5 C5 D5/12 E5/2 F5/2
		 E5/8 R G4 C5/2 D5/2 C5/2 D5/2 E5/2 F5/2 E5/2 F5/2 G5 D5 E5 D5 C5 D5/2 E5/2 D5 C5
		 B4/12 G4 B4 G4 D5 B4 G5 F#5/2 E5/2 D5/2 C5/2 B4/2 A4/2 G4/8 B4/6 A4/2
		 G4/8 R/8 C5/8 C5/6 G4/2 A4 F4 R C5 F5/6 E5/2 D5/6 C5/2
		 C5 B4/8 G4 G5/8 F5/8 E5/2 C5/2 F5/2 D5/2 G5 F5 E5/8 D5/6 C5/2
		 C5/8 R/8 E5/8 R E5 F5 F5 R E5 F5/6 E5/2 D5/6 C5/2
		 B4/16 G5/8 F5/8 E5/2 C5/2 F5/2 D5/2 G5 F5 E5/8 D5/8
		 C5/8 R/8 E5/8 R E5 F5 F5 R E5 F5/6 E5/2 D5/6 C5/2
		 B4/16 G5/8 F5/8 E5/2 C5/2 F5/2 D5/2 G5 F5 E5/8 D5/8
		 C5/8 R/8`),
	// Songbook
	score("Saint Patrick’s Day", 140, 6, 8, 2,
		`G3/2 C4/3 D4/1 C4/2 C4/2 D4/2 E4/2 G4/3 A4/1 G4/2 G4/2 E4/2 C4/2 D4/3 C4/1 D4/2 E4/2 C4/2 G3/2
		 A3/3 B3/1 A3/2 A3 G3/2 C4/3 D4/1 C4/2 C4/3 D4/1 E4/2 G4/3 A4/1 G4/2 G4/2 E4/2 C4/2 D4/3 C4/1 D4/2 E4/2 C4/2 G3/2
		 A3 B3/2 C4 G4/2 G4/2 A4/2 B4/2 C5 A4/2 B4 G4/2 A4 E4/2 G4/2 A4/2 B4/2 C5/2 B4/2 A4/2
		 B4/2 A4/2 G4/2 A4 G4/1 G4/1 G4/2 A4/2 B4/2 C5 A4/2 B4/2 A4/2 G4/2 A4 B4/1 C5/1 C4/3 D4/1 C4/2 C4/3 D4/1 E4/2
		 G4/3 A4/1 G4/2 G4/3 E4/1 C4/2 D4/3 C4/1 D4/2 E4/2 C4/2 G3/2 A3/3 B3/1 A3/2 A3 G3/2 C4/3 D4/1 C4/2 C4/3 D4/1 E4/2
		 G4/3 A4/1 G4/2 G4/3 E4/1 C4/2 D4/3 C4/1 D4/2 E4/2 C4/2 G3/2 A3 B3/2 C4`),
	// Traditional Japanese. https://mail.vfmc.org.au/FiresideFiddlers/SakuraAsSungNoFlatsSharps.pdf
	score("Sakura Sakura", 64, 2, 4, 0,
		`A4 A4 B4/8 A4 A4 B4/8
		 A4 B4 C5 B4 A4 B4/2 A4/2 F4/8
		 E4 C4 E4 F4 E4 E4/2 C4/2 B3/8
		 A4 B4 C5 B4 A4 B4/2 A4/2 F4/8
		 E4 C4 E4 F4 E4 E4/2 C4/2 B3/8
		 A4 A4 B4/8 A4 A4 B4/8
		 E4 F4 B4/2 A4/2 F4 E4/8`),
	// Songbook
	score("Santa Lucia", 60, 3, 8, 0,
		`G4/2 G4/3 C5/1 C5/1 B4/1 B4 F4/2 F4/3 A4/1 A4/1 G4/1 G4
		 E4/2 A4/2 G4/2 G4/1 F#4/1 F4 F4/2 E4/2 D4/2 A4/2 G4
		 G4/2 G4/3 C5/1 C5/1 B4/1 B4 F4/2 F4/3 A4/1 A4/1 G4/1 G4
		 E4/2 A4/2 G4/2 G4/1 F#4/1 F4 F4/2 E4/2 D4/2 A4/2 G4
		 E5/2 D5/2 C5/2 B4/1 A4/1 D5 D5/2 C5/2 A4/2 F#4/1 G4/1 C5
		 E5/1 C5/1 C5/1 G4/1 G4/1 E4/1 F4/1 D5/1 D5 D5/2 A4/3 B4/1 D5/2 C5
		 E5/2 D5/2 C5/2 B4/1 A4/1 D5 D5/2 C5/2 A4/2 F#4/1 G4/1 C5
		 E5/1 C5/1 C5/1 G4/1 G4/1 E4/1 F4/1 D5/1 D5 D5/2 E5/3 D5/1 D5/2 C5`),
	// Songbook
	score("Shenandoah", 104, 2, 2, 8,
		`G3/8 C4 C4 C4/12 D4 E4 F4 A4 G4/20
		 C5 B4 A4/20 G4 A4 G4 E4 G4/20
		 G4/8 A4 A4 A4/12 E4 G4 E4 D4 C4/20
		 D4/8 E4/20 C4 E4 A4 G4/24
		 C4 D4 E4/12 C4 D4/8 C4/16`),
	// Open Hymnal
	score("Silent Night", 60, 3, 4, 0,
		`G4/3 A4/1 G4/2 E4/6 G4/3 A4/1 G4/2 E4/6 D5 D5/2 B4/6 C5 C5/2 G4/6
		 A4 A4/2 C5/3 B4/1 A4/2 G4/3 A4/1 G4/2 E4/6 A4 A4/2 C5/3 B4/1 A4/2 G4/3 A4/1 G4/2 E4/6
		 D5 D5/2 F5/3 D5/1 B4/2 C5/6 E5/6 C5/2 G4/2 E4/2 G4/3 F4/1 D4/2 C4/12`),
	// Practice arrangements
	score("Skip to My Lou", 116, 4, 4, 0,
		`E4 C4 E4 C4 E4 G4 G4/8 D4 B3 D4 B3 D4 F4 F4/8
		 E4 C4 E4 C4 E4 G4 G4/8 F4 D4 D4 B3 C4/16`),
	// Open Hymnal
	score("Tallis’ Canon", 100, 4, 4, 4,
		`C5 C5 B4 C5 C5 D5 D5 E5 C5 F5 F5 E5 E5
		 D5 D5 C5 G5 F5 D5 E5 E5 D5 D5 C5 G4 A4 B4 C5 E5
		 D5 D5 C5`),
	// Songbook
	score("The Ash Grove", 110, 3, 4, 4,
		`G4 C5 E5 G5/2 F5/2 E5 C5 C5 D5 F5/2 E5/2 D5/2 C5/2
		 B4 G4 G4 C5 E5/2 D5/2 C5/2 B4/2 A4 F4 A4 G4 C5 B4
		 C5/8 G4 C5 E5 G5/2 F5/2 E5 C5 C5 D5 F5/2 E5/2 D5/2 C5/2
		 B4 G4 G4 C5 E5/2 D5/2 C5/2 B4/2 A4 F4 A4 G4 C5 B4
		 C5/8 E5/2 F5/2 G5 E5/2 F5/2 G5/2 A5/2 G5 F5 E5 F5 D5/2 E5/2 F5/2 G5/2
		 F5 E5 D5 E5 C5/2 D5/2 E5/2 F5/2 E5 D5 C5 B4 G5 F#5
		 G5 R G4 C5 E5 G5/2 F5/2 E5 C5 C5 D5 F5/2 E5/2 D5/2 C5/2
		 B4 G4 G4 C5 E5/2 D5/2 C5/2 B4/2 A4 F4 A4 G4 C5 B4
		 C5/8`),
	// Songbook
	score("The Battle Cry of Freedom", 100, 4, 4, 4,
		`C5/2 D5/2 E5/2 E5/2 E5/3 D5/1 C5 A4/3 B4/1 C5/2 C5/2 C5/3 B4/1 A4/8 G4 G4/3 F4/1 E4/2 G4/2 C5/3 D5/1
		 E5/8 D5 C5/2 D5/2 E5/2 E5/2 E5/3 D5/1 C5 A4/3 B4/1 C5/2 C5/2 C5/3 B4/1 A4/8 G4 G4/3 F4/1 E4/2 G4/2 C5/3 E5/1
		 D5/8 C5 R/2 G5/2 G5 E5/3 F5/1 G5/2 A5 G5/2 G5 E5/3 F5/1 G5/8 G5 E5/3 F5/1 G5/2 A5/6
		 G5 E5/3 C5/1 D5 C5/2 D5/2 E5/2 E5/2 E5/3 D5/1 C5 A4 C5/2 C5/2 C5/3 B4/1 A4/8 G4 G4/3 F4/1 E4/2 G4/2 C5/3 E5/1
		 D5/8 C5`),
	// Songbook
	score("The Battle Hymn of the Republic", 100, 4, 4, 2,
		`G4/1 G4/1 G4/3 G4/1 G4/3 F4/1 E4/3 G4/1 C5/3 D5/1 E5/3 E5/1 E5/3 D5/1 C5 C5/3 B4/1 A4/3 A4/1 A4/3 B4/1 C5/3 B4/1 C5/3 A4/1
		 G4/3 A4/1 G4/3 E4/1 G4 G4/3 G4/1 G4/3 G4/1 G4/3 F4/1 E4/3 G4/1 C5/3 D5/1 E5/3 E5/1 E5/3 D5/1 C5 C5 D5 D5 C5 B4
		 C5/16 G4/6 F4/2 E4/3 G4/1 C5/3 D5/1 E5/8 C5/8 A4/6 B4/2 C5/3 B4/1 C5/3 A4/1
		 G4/8 E4/8 G4/6 F4/2 E4/3 G4/1 C5/3 D5/1 E5/8 C5 C5 D5 D5 C5 B4
		 C5/12 R/2`),
	// Songbook
	score("The Blue Bells of Scotland", 120, 4, 4, 4,
		`G4 C5/8 B4 A4 G4/8 A4 B4/2 C5/2 E4 E4 F4 D4
		 C4/12 G4 C5/8 B4 A4 G4/8 A4 B4/2 C5/2 E4 E4 F4 D4
		 C4/12 G4 E4 C4 E4 G4 C5/8 A4 B4/2 C5/2 B4 G4 A4 F#4
		 G4/8 A4 B4 C5/8 B4 A4 G4/8 A4 B4/2 C5/2 E4 E4 F4 D4
		 C4/12`),
	// Practice arrangements
	score("The Farmer in the Dell", 126, 6, 8, 2,
		`G3/2 C4 C4/2 C4 C4/2 C4/6 R G3/2 C4 C4/2 D4 D4/2
		 D4/6 R E4/2 E4 E4/2 F4 F4/2 G4/6 G4 F4/2 E4 C4/2 D4 B3/2
		 C4/6`),
	// Open Hymnal
	score("The First Noel", 100, 3, 4, 4,
		`E4/2 D4/2 C4/6 D4/2 E4/2 F4/2 G4/8 A4/2 B4/2 C5 B4 A4
		 G4/8 A4/2 B4/2 C5 B4 A4 G4 A4 B4 C5 G4 F4
		 E4/8 E4/2 D4/2 C4/6 D4/2 E4/2 F4/2 G4/8 A4/2 B4/2 C5 B4 A4
		 G4/8 A4/2 B4/2 C5 B4 A4 G4 A4 B4 C5 G4 F4
		 E4/8 E4/2 D4/2 C4/6 D4/2 E4/2 F4/2 G4/8 C5/2 B4/2 A4/8 A4
		 G4/8 G4 C5 B4 A4 G4 A4 B4 C5 G4 F4
		 E4/8`),
	// Songbook
	score("The Flowers that Bloom in the Spring", 140, 6, 8, 2,
		`C5/2 C5/3 D5/1 C5/2 C5/3 D5/1 C5/2 C5/2 R/2 G5/2 G5/2 R/2 E5/2 E5/3 D5/1 C5/2 D5/2 G4/2 D5/2
		 C5/6 R C5/2 C5/3 D5/1 C5/2 C5/3 D5/1 C5/2 C5/2 R/2 G5/2 G5/2 R/2 E5/2 E5/3 F5/1 E5/2 E5/3 F5/1 E5/2
		 E5/2 R/2 A5/2 A5/2 R/2 E5/1 E5/1 D5/3 E5/1 D5/2 D5/3 E5/1 D5/2 G5/6 G4 E5/2 D5/3 E5/1 D5/2 D5/3 E5/1 D5/2
		 G4/6 R G4/2 A4/2 B4/2 C5/2 F5/2 E5/2 F5/2 D5/2 C5/2 D5/2 B4 G4/2 A4/2 B4/2 C5/2 F5/2 E5/2 F5/2
		 D5/2 C5/2 D5/2 B4 G4/2 C5/3 C5/1 C5/2 C5/2 G5/2 G4/2 C5/3 C5/1 C5/2 C5/2 G5/2 G4/2 E5/3 D5/1 C5/2 D5/2 B4/2 G4/2
		 C5/6 R G4/2 C5/3 C5/1 C5/2 C5/2 G5/2 G4/2 C5/3 C5/1 C5/2 C5/2 C6 D5/3 E5/1 F5/2 D5 G5/2
		 C5/6 R`),
	// Songbook
	score("The Girl I Left Behind Me", 180, 4, 4, 4,
		`C5/2 B4/2 A4 F4 E4/6 D4/2 E4 C4 A3 B3 C4/6 C4/2 C4/2 D4/2 E4/2 F4/2
		 G4/6 F4/2 E4 C5/2 B4/2 A4 G4/2 F4/2 E4/6 D4/2 E4 C4 A3 C4 B3 D4 G3 A3/2 B3/2
		 C4/8 C4 G4/2 F4/2 E4 G4 A4 B4 C5 G4 E4 C4/2 D4/2 E4 G4 A4 B4
		 C5/8 B4 C5/2 B4/2 A4 G4/2 F4/2 E4 D4 E4 C4 A3 B3/2 C4/2 B3 D4 G3 A3/2 B3/2
		 C4/8 C4`),
	// Songbook
	score("The Harp that Once Through Tara’s Halls", 100, 4, 4, 4,
		`C4 G4/6 A4/2 G4 E4 A4/6 B4/2 C5 A4 G4/6 E4/2 D4/6 E4/2
		 C4/8 R G4 C5/6 B4/2 C5 D5 C5 B4 A4 G4 A4 G4 C5 E4
		 G4/8 R G4 C5/6 B4/2 C5 E5/2 D5/2 C5 B4 A4 G4 A4 G4 F4 E4
		 A4/8 R B4 C5/6 B4/2 A4 G4 A4 B4 C5 A4 G4 E4 D4/6 E4/2
		 C4/12`),
	// Songbook
	score("The Old Folks at Home", 110, 4, 4, 0,
		`E4/8 D4/2 C4/2 E4/2 D4/2 C4 C5 A4/2 C5/6 G4/8 E4 C4 D4/12 R
		 E4/8 D4/2 C4/2 E4/2 D4/2 C4 C5 A4/2 C5/6 G4 E4/3 C4/1 D4 D4 C4/12 R
		 E4/8 D4/2 C4/2 E4/2 D4/2 C4 C5 A4/2 C5/6 G4/8 E4 C4 D4/12 R
		 E4/8 D4/2 C4/2 E4/2 D4/2 C4 C5 A4/2 C5/6 G4 E4/3 C4/1 D4 D4 C4/12 R
		 B4/6 C5/2 D5 G4 G4/6 A4/2 G4 C5 C5 A4 F4 A4 G4/12 R
		 E4/8 D4/2 C4/2 E4/2 D4/2 C4 C5 A4/2 C5/6 G4 E4/3 C4/1 D4 D4/3 D4/1 C4/12 R`),
	// Songbook
	score("The Old Rugged Cross", 90, 6, 8, 2,
		`E4/1 F4/1 G4/3 F#4/1 A4/2 G4 G4/1 G4/1 A4/3 G#4/1 B4/2 A4 A4/1 A4/1 B4/3 A4/1 G4/2 F4/2 G4/2 F4/2
		 E4/10 E4/1 F4/1 G4/3 F#4/1 A4/2 G4 G4/1 G4/1 A4/3 G#4/1 B4/2 A4 A4/1 A4/1 B4/3 A4/1 G4/2 F5/2 E5/2 D5/2
		 C5/10 B4/1 C5/1 D5/3 D5/1 D5/2 D5/2 C5/2 B4/2 C5/10 C5/1 B4/1 A4/3 A4/1 A4/2 C5/2 B4/2 A4/2
		 G4/10 G4/1 C5/1 E5/3 E5/1 E5/2 E5/2 F5/2 E5/2 A4/10 F5/1 F5/1 E5/3 D5/1 C5/2 G4/2 B4/2 D5/2
		 C5/10`),
	// Songbook
	score("The Tailor and the Mouse", 180, 4, 4, 4,
		`E5 C5 A4 A4 A4 G4 E4 G4/8 E4 E4/2 E4/2 E4 E5
		 C5/8 A4 E5 C5 A4 A4 A4 G4 E4 G4/8 E4 E4/2 E4/2 E4 E5
		 C5/8 A4 R C5 A4/2 A4/2 A4 A4 C5 A4 A4 A4 B4 D5 D5 D5
		 B4/8 D5 R C5 A4/2 A4/2 A4 A4 G4 E4/2 E4/2 G4/8 E4 E4/2 E4/2 E4 E5
		 C5/8 A4`),
	// Songbook
	score("The Vicar of Bray", 90, 4, 4, 4,
		`G4 C5 B4/2 A4/2 G4 A4 F4 G4 E4 F4 G4 C4 F4 E4
		 D4/8 C4 G4 C5 B4/2 A4/2 G4 A4 F4 G4 E4 F4 G4 C4 F4 E4
		 D4/8 C4 G4 C5 A4 B4 G4 C5 B4/2 A4/2 B4 G4 C5 B4/2 C5/2 D5 C5/2 B4/2
		 A4/8 G4 G4 C5 B4/2 A4/2 G4 A4 F4 G4 E4 F4 G4 C4 F4 E4
		 D4/8 C4 G4 C5 B4/2 A4/2 B4 G4 C5 B4/2 A4/2 B4 G4 C5 B4/2 C5/2 D5 C5/2 B4/2
		 A4/8 G4 G4 C5 B4/2 A4/2 G4 A4 F4 G4 E4 F4 G4 C4/2 C4/2 F4/2 F4/2 E4
		 D4/8 C4`),
	// Open Hymnal
	score("The Water Is Wide", 130, 4, 4, 12,
		`G4 C5 D5 E5/20 D5 C5 A4 G4/20
		 G4 C5 B4 C5/20 D5 E5 F5/2 E5/2 D5/20
		 D5 E5 F5 G5/20 F5/2 E5/2 D5 C5 E5/20
		 D5 C5 A4 G4/20 G4 A4 C5 C5/16`),
	// Practice arrangements
	score("Three Blind Mice (theme)", 116, 6, 8, 0,
		`E4/6 D4/6 C4/12 E4/6 D4/6 C4/12
		 G4/6 F4 F4/2 E4/12 G4/6 F4 F4/2 E4/12`),
	// Songbook
	score("Tit-Willow", 67, 6, 8, 2,
		`G4/1 G4/1 E5/2 D5/2 C5/2 C5/2 B4/2 C5/2 D5/2 C5/2 A4/2 G4/2 R/2 E4/1 F4/1 G4/1 C5/1 R/2 G4/2 G4/1 D5/1 R/2 G4/2
		 G4/1 C5/5 R G4/1 G4/1 E5/2 D5/2 C5/2 C5/2 B4/2 C5/2 D5/2 C5/2 A4/2 G4/2 R/2 C5/1 C5/1 B4/1 D5/1 R/2 B4/2 A4/1 D5/1 R/2 A4/2
		 B4/1 G4/5 R G4/1 A4/1 A#4/3 C5/1 A#4/2 A4/3 G#4/1 A4/2 E5/2 D5/2 C#5/2 D5/2 R/2 G4/1 A4/1 A#4/3 C5/1 A#4/2 A4/3 G#4/1 A4/2
		 E5/2 D5/2 C#5/2 D5/2 R/2 D5/1 E5/1 F5/3 E5/1 D5/2 C5/2 A4/2 C5/2 E5/3 D5/1 C5/2 D5/2 R/2 G4/2 G4/1 C5/1 R/2 G4/2 A4/1 C5/1 R/2 A4/2
		 G4/1 C5/5 R`),
	// Songbook
	score("Tramp! Tramp! Tramp!", 90, 4, 4, 4,
		`G4/3 F4/1 E4/1 G4/3 C5/3 D5/1 C5 C5/3 B4/1 A4/1 C5/3 C5/3 A4/1 G4 G4/3 F4/1 E4/3 G4/1 C5/3 D5/1 E5/3 E5/1 D5/3 C5/1
		 D5/12 G4/3 F4/1 E4/3 G4/1 C5/3 D5/1 C5 C5/3 B4/1 A4/3 C5/1 C5/3 A4/1 G4 E5/3 D5/1 C5/3 B4/1 C5/3 A4/1 B4/3 G4/1 B4/3 D5/1
		 C5/12 R E5 E5 E5/3 D5/1 C5/3 A4/1 G4/8 C5/8 D5 D5 E5/3 D5/1 C5/3 E5/1
		 D5/12 G4/3 F4/1 E4/3 G4/1 C5/3 D5/1 C5 C5/3 B4/1 A4/3 C5/1 C5/3 A4/1 G4 E5/3 D5/1 C5/3 B4/1 C5/3 A4/1 B4/3 G4/1 B4/1 D5/3
		 C5/12`),
	// Open Hymnal
	score("We Gather Together", 100, 3, 4, 4,
		`G4 G4/6 A4/2 G4 E4 F4 G4 F4/6 E4/2 D4
		 E4 C4 G4 G4/6 A4/2 B4 C5/6 D5/2 B4 A4/6 G4/2 A4
		 G4/8 G4 G4/6 A4/2 B4 C5 G4 G4 G4/6 A4/2 F4/2 G4/2
		 E4 C4 C4 F4/6 G4/2 A4/2 F4/2 G4/6 F4/2 E4/2 E4/2 F4 D4/6 C4/2
		 C4/8`),
	// Practice arrangements
	score("We Wish You a Merry Christmas", 120, 3, 4, 4,
		`G3 C4 C4/2 D4/2 C4/2 B3/2 A3 A3 A3 D4 D4/2 E4/2 D4/2 C4/2
		 B3 G3 G3 E4 E4/2 F4/2 E4/2 D4/2 C4 A3 G3/2 G3/2 A3 D4 B3
		 C4/8`),
	// Open Hymnal
	score("Were You There?", 100, 4, 4, 8,
		`G3 C4 E4/8 E4 E4 D4 C4 E4/6 D4/2 C4/8 C4 E4
		 G4/8 G4 G4 A4 G4 G4/6 E4/2 D4/16 G4/8 C5/6 A4/2
		 G4/16 A4 G4/8 E4 E4/6 D4/2 C4 C4 D4 C4/8 C4
		 C4/8 G3 G3/12 C4 F4 E4/8 E4 E4 D4 C4 E4/6 D4/2
		 C4/16`),
	// Songbook
	score("When Johnny Comes Marching Home", 104, 6, 8, 2,
		`A4/2 E4/2 A4/2 A4/2 A4 B4/2 C5 B4/2 C5 A4/2 G4/10 E4/2
		 G4/10 A4/2 E4/2 A4/2 A4/2 A4 B4/2 C5 B4/2 C5 D5/2 E5/10 C5/2
		 E5/10 C5/1 D5/1 E5 E5/2 E5/2 D5/2 C5/2 D5 D5/2 D5 B4/2 C5 C5/2 C5/2 B4/2 A4/2
		 B4 B4/2 B4/2 C5/2 D5/2 E5/6 D5/6 C5/6 B4/6 A4/2 A4/2 A4/2 A4 G4/2
		 A4/10`),
	// Practice arrangements
	score("When the Saints Go Marching In", 108, 4, 4, 12,
		`C4 E4 F4 G4/16 R C4 E4 F4 G4/16
		 R C4 E4 F4 G4/8 E4/8 C4/8 E4/8 D4/16
		 R E4 E4 D4 C4/12 C4 E4/8 G4/8 G4 F4/12
		 R E4 F4 G4 E4/8 C4/8 D4/8 C4/8`),
	// Songbook
	score("When You and I Were Young, Maggie", 100, 4, 4, 4,
		`G4 G4 E4/3 D4/1 C4 D4/3 C4/1 C4/8 A3/2 C4 A3/2 G3 C4 E4 G4
		 D4/12 G4 G4 E4/3 D4/1 C4 D4/3 C4/1 C4/8 A3/2 C4 A3/2 G3 C4/3 E4/1 G4 D4/3 E4/1
		 C4/12 C4 A4 A4/3 A4/1 F4 A4/3 A4/1 G4/8 E4/2 G4 E4/2 D4 G4 G4/2 F#4/2 B4/2 A4/2
		 G4/12 G4 G4 E4/3 D4/1 C4 D4/3 C4/1 C4/8 A3/2 C4 A3/2 G3 C4/3 E4/1 G4 D4/3 E4/1
		 C4/12 C4 A4 A4/3 A4/1 F4 A4/3 A4/1 G4/8 E4/2 G4/2 E4/3 E4/1 D4 G4/2 G4/2 G4/2 F#4/2 B4/2 A4/2
		 G4/8 R G4/2 G4/2 G4 E4/3 D4/1 C4 D4/2 C4/2 C4/8 A3/2 C4 A3/2 G3 C4/3 E4/1 G4 D4/3 E4/1
		 C4/12`),
	// Practice arrangements
	score("Yankee Doodle (theme)", 116, 4, 4, 0,
		`C4/2 C4/2 D4/2 E4/2 C4/2 E4/2 D4 C4/2 C4/2 D4/2 E4/2 C4 B3 C4/2 C4/2 D4/2 E4/2 F4/2 E4/2 D4/2 C4/2 B3/2 G3/2 A3/2 B3/2 C4 C4`),
}
