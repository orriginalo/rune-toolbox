package notice

import (
	"encoding/binary"
	"math"
)

// Soft, original PCM cues. Scale samples in the host, independent of system volume.
func Wave(kind string, volume float64) []byte {
	const rate = 22050
	duration := .36
	if kind == "timer" {
		duration = .9
	}
	count := int(duration * rate)
	data := make([]byte, 44+count*2)
	copy(data, "RIFF")
	binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
	copy(data[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(data[16:], 16)
	binary.LittleEndian.PutUint16(data[20:], 1)
	binary.LittleEndian.PutUint16(data[22:], 1)
	binary.LittleEndian.PutUint32(data[24:], rate)
	binary.LittleEndian.PutUint32(data[28:], rate*2)
	binary.LittleEndian.PutUint16(data[32:], 2)
	binary.LittleEndian.PutUint16(data[34:], 16)
	copy(data[36:], "data")
	binary.LittleEndian.PutUint32(data[40:], uint32(count*2))
	for i := 0; i < count; i++ {
		t := float64(i) / rate
		attack := math.Min(1, t/.015)
		decay := math.Exp(-t * 10)
		sample := math.Sin(2*math.Pi*580*t) * decay
		switch kind {
		case "success":
			sample = (math.Sin(2*math.Pi*523.25*t) + math.Sin(2*math.Pi*659.25*t) + math.Sin(2*math.Pi*783.99*t)) / 3 * decay
		case "warn", "error":
			phase := math.Mod(t, .17)
			sample = math.Sin(2*math.Pi*260*phase) * math.Exp(-phase*28)
			if phase > .10 {
				sample = 0
			}
		case "timer":
			sample = (math.Sin(2*math.Pi*440*t) + .25*math.Sin(2*math.Pi*881*t)) * math.Exp(-t*5) / 1.25
		}
		end := math.Min(1, (duration-t)/.03)
		value := int16(sample * attack * end * math.Max(0, math.Min(1, volume)) * .22 * 32767)
		binary.LittleEndian.PutUint16(data[44+i*2:], uint16(value))
	}
	return data
}
