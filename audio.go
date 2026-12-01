package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
)

const sampleRate = 22050

type sound struct {
	name string
	wave func(phase, seconds float64) float64
}

var sounds = []sound{
	{"Soft tone", func(p, _ float64) float64 { return partials(p, 1, 1, 0.2) }},
	{"Plucked string", func(p, t float64) float64 {
		return 0.6 * partials(p, math.Exp(-1.5*t), 1, 1.0/2, 1.0/3, 1.0/4, 1.0/5, 1.0/6, 1.0/7, 1.0/8)
	}},
	{"Electric piano", func(p, t float64) float64 {
		return math.Sin(p+1.2*math.Exp(-5*t)*math.Sin(p)) * math.Exp(-1.2*t)
	}},
	{"Organ", func(p, _ float64) float64 { return 0.6 * partials(p, 1, 1, 0.5, 0.35, 0.25, 0, 0.15, 0, 0.1) }},
	{"Reed", func(p, _ float64) float64 { return partials(p, 1, 1, 0, 1.0/3, 0, 1.0/5, 0, 1.0/7) }},
}

func partials(phase, damping float64, levels ...float64) float64 {
	value, fade := 0.0, 1.0
	for i, level := range levels {
		fade *= damping
		value += level * fade * math.Sin(float64(i+1)*phase)
	}
	return value
}

// Render mono, 16-bit PCM. The short attack and release separate repeated pitches.
func renderWAV(notes []scoreNote, bpm int, voice sound) []byte {
	samples := func(sixteenths int) int { return sixteenths * sampleRate * 15 / bpm }
	count := 0
	for _, n := range notes {
		count += samples(n.duration + n.rest)
	}
	wav := make([]byte, 44+count*2)
	copy(wav, "RIFF")
	binary.LittleEndian.PutUint32(wav[4:], uint32(len(wav)-8))
	copy(wav[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(wav[16:], 16)
	binary.LittleEndian.PutUint16(wav[20:], 1) // PCM
	binary.LittleEndian.PutUint16(wav[22:], 1) // mono
	binary.LittleEndian.PutUint32(wav[24:], sampleRate)
	binary.LittleEndian.PutUint32(wav[28:], sampleRate*2)
	binary.LittleEndian.PutUint16(wav[32:], 2)
	binary.LittleEndian.PutUint16(wav[34:], 16)
	copy(wav[36:], "data")
	binary.LittleEndian.PutUint32(wav[40:], uint32(count*2))

	offset := 44
	for _, n := range notes {
		length := samples(n.duration)
		sounding := length - min(length/8, sampleRate/25)
		frequency := 440 * math.Exp2(float64(n.midi-69)/12)
		for i := 0; i < sounding; i++ {
			seconds := float64(i) / sampleRate
			attack := min(1.0, float64(i)/(sampleRate*0.008))
			release := min(1.0, float64(sounding-1-i)/(sampleRate*0.035))
			value := voice.wave(2*math.Pi*frequency*seconds, seconds) * attack * release
			binary.LittleEndian.PutUint16(wav[offset+2*i:], uint16(int16(9000*value)))
		}
		offset += samples(n.duration+n.rest) * 2
	}
	return wav
}

func playNotes(ctx context.Context, notes []scoreNote, bpm int, voice sound) error {
	for _, name := range []string{"afplay", "aplay", "paplay", "ffplay"} {
		if p, err := exec.LookPath(name); err == nil {
			return runPlayer(ctx, name, p, notes, bpm, voice)
		}
	}
	return errors.New("Audio needs afplay, aplay, paplay or ffplay on your PATH.")
}

func runPlayer(ctx context.Context, name, path string, notes []scoreNote, bpm int, voice sound) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	wav := renderWAV(notes, bpm, voice)
	cmd := exec.CommandContext(ctx, path)
	cmd.Stdin = bytes.NewReader(wav)
	switch name {
	case "afplay":
		// Core Audio needs seekable input. Unlink the open file so even an
		// immediate quit during playback leaves no recording on disk.
		f, err := os.CreateTemp("", "guitar-theory-*.wav")
		if err != nil {
			return err
		}
		defer f.Close()
		if err := os.Remove(f.Name()); err != nil {
			return err
		}
		if _, err := f.Write(wav); err != nil {
			return err
		}
		if _, err := f.Seek(0, 0); err != nil {
			return err
		}
		cmd.Stdin = f
		cmd.Args = append(cmd.Args, "/dev/stdin")
	case "ffplay":
		cmd.Args = append(cmd.Args, "-nodisp", "-autoexit", "-loglevel", "error", "-i", "pipe:0")
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Playback failed (%s). Check your audio output and replay.", name)
	}
	return nil
}
