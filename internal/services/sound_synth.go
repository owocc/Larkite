package services

import (
	"encoding/binary"
	"math"
	"sync"

	"github.com/larkite/larkite/internal/models"
)

const synthSampleRate = 44100

var (
	synthCacheMu sync.Mutex
	synthCache   = make(map[models.NotificationSoundTone][]byte)
)

// SynthesizeNotificationWAV generates a short, pleasant 16-bit mono PCM WAV chime
// for built-in notification tones. Returns nil for SoundToneNone or SoundToneSystem.
func SynthesizeNotificationWAV(tone models.NotificationSoundTone) []byte {
	if tone == models.SoundToneNone || tone == models.SoundToneSystem {
		return nil
	}
	synthCacheMu.Lock()
	if cached, ok := synthCache[tone]; ok {
		synthCacheMu.Unlock()
		return cached
	}
	synthCacheMu.Unlock()

	var samples []float64
	switch tone {
	case models.SoundTonePop:
		samples = synthPop()
	case models.SoundToneBamboo:
		samples = synthBamboo()
	case models.SoundToneAurora:
		samples = synthAurora()
	default:
		samples = synthNote()
	}

	wav := encodePCM16WAV(samples, synthSampleRate)
	synthCacheMu.Lock()
	synthCache[tone] = wav
	synthCacheMu.Unlock()
	return wav
}

// synthNote produces a crisp two-note rising chime (C6 -> G6) reminiscent of Telegram.
func synthNote() []float64 {
	dur := 0.34
	n := int(dur * synthSampleRate)
	out := make([]float64, n)
	addTone(out, 0.00, 0.16, 1046.50, 0.36, 12.0) // C6
	addTone(out, 0.00, 0.14, 2093.00, 0.10, 18.0) // harmonic
	addTone(out, 0.09, 0.24, 1567.98, 0.42, 10.5) // G6
	addTone(out, 0.09, 0.20, 3135.96, 0.09, 16.0) // harmonic
	return out
}

// synthPop produces a short, soft pitch-gliding bubble pop.
func synthPop() []float64 {
	dur := 0.18
	n := int(dur * synthSampleRate)
	out := make([]float64, n)
	var phase float64
	for i := 0; i < n; i++ {
		t := float64(i) / synthSampleRate
		// Smooth upward pitch sweep 520 Hz -> 1180 Hz
		freq := 520.0 + 660.0*(1.0-math.Exp(-t*28.0))
		phase += 2.0 * math.Pi * freq / synthSampleRate
		attack := min(1.0, t/0.006)
		decay := math.Exp(-t * 24.0)
		out[i] = 0.48 * attack * decay * math.Sin(phase)
	}
	return out
}

// synthBamboo produces a warm wooden marimba-like double tap.
func synthBamboo() []float64 {
	dur := 0.28
	n := int(dur * synthSampleRate)
	out := make([]float64, n)
	addTone(out, 0.00, 0.11, 783.99, 0.40, 24.0)  // G5
	addTone(out, 0.00, 0.08, 2351.97, 0.12, 40.0) // woody overtone
	addTone(out, 0.08, 0.18, 1174.66, 0.42, 20.0) // D6
	addTone(out, 0.08, 0.12, 3523.98, 0.08, 36.0)
	return out
}

// synthAurora produces a soft luminous three-note major triad arpeggio.
func synthAurora() []float64 {
	dur := 0.46
	n := int(dur * synthSampleRate)
	out := make([]float64, n)
	addTone(out, 0.00, 0.34, 880.00, 0.26, 7.5)  // A5
	addTone(out, 0.06, 0.34, 1108.73, 0.24, 7.5) // C#6
	addTone(out, 0.12, 0.34, 1318.51, 0.28, 7.0) // E6
	return out
}

func addTone(buf []float64, startSec, durSec, freq, amp, decayRate float64) {
	startIdx := int(startSec * synthSampleRate)
	length := int(durSec * synthSampleRate)
	for i := 0; i < length; i++ {
		idx := startIdx + i
		if idx < 0 || idx >= len(buf) {
			continue
		}
		t := float64(i) / synthSampleRate
		attack := min(1.0, t/0.005)
		env := attack * math.Exp(-t*decayRate)
		// Gentle fade-out in final 10ms to avoid clicks.
		if rem := durSec - t; rem < 0.010 && rem >= 0 {
			env *= rem / 0.010
		}
		buf[idx] += amp * env * math.Sin(2.0*math.Pi*freq*t)
	}
}

func encodePCM16WAV(samples []float64, sampleRate int) []byte {
	const (
		numChannels   = 1
		bitsPerSample = 16
	)
	dataSize := len(samples) * numChannels * (bitsPerSample / 8)
	buf := make([]byte, 44+dataSize)

	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], uint32(36+dataSize))
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16)
	binary.LittleEndian.PutUint16(buf[20:22], 1) // PCM
	binary.LittleEndian.PutUint16(buf[22:24], numChannels)
	binary.LittleEndian.PutUint32(buf[24:28], uint32(sampleRate))
	byteRate := sampleRate * numChannels * (bitsPerSample / 8)
	binary.LittleEndian.PutUint32(buf[28:32], uint32(byteRate))
	blockAlign := numChannels * (bitsPerSample / 8)
	binary.LittleEndian.PutUint16(buf[32:34], uint16(blockAlign))
	binary.LittleEndian.PutUint16(buf[34:36], bitsPerSample)
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], uint32(dataSize))

	offset := 44
	for _, s := range samples {
		if s > 1.0 {
			s = 1.0
		} else if s < -1.0 {
			s = -1.0
		}
		v := int16(math.Round(s * 32767.0))
		binary.LittleEndian.PutUint16(buf[offset:offset+2], uint16(v))
		offset += 2
	}
	return buf
}
