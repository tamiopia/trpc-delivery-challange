package media

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
)

// InspectWAV decodes a 16-bit mono or stereo WAV and computes duration and RMS level.
func InspectWAV(data []byte) (seconds float64, rms float64, err error) {
	samples, sampleRate, err := DecodeWAV(data)
	if err != nil {
		return 0, 0, err
	}
	if len(samples) == 0 || sampleRate <= 0 {
		return 0, 0, nil
	}

	seconds = float64(len(samples)) / float64(sampleRate)
	var sumSquares float64
	for _, s := range samples {
		f := float64(s)
		sumSquares += f * f
	}
	rms = math.Sqrt(sumSquares / float64(len(samples)))
	return seconds, rms, nil
}

// DecodeWAV parses 16-bit PCM WAV bytes into samples and sample rate.
func DecodeWAV(data []byte) (samples []int16, sampleRate int, err error) {
	if len(data) < 44 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return nil, 0, fmt.Errorf("invalid WAV format header")
	}

	r := bytes.NewReader(data[12:])
	var channels uint16
	var bitDepth uint16
	var audioData []byte

	for r.Len() > 8 {
		var chunkID [4]byte
		var chunkSize uint32
		if err := binary.Read(r, binary.BigEndian, &chunkID); err != nil {
			break
		}
		if err := binary.Read(r, binary.LittleEndian, &chunkSize); err != nil {
			break
		}

		id := string(chunkID[:])
		switch id {
		case "fmt ":
			var audioFormat uint16
			var numChannels uint16
			var sRate uint32
			var byteRate uint32
			var blockAlign uint16
			var bitsPerSample uint16

			_ = binary.Read(r, binary.LittleEndian, &audioFormat)
			_ = binary.Read(r, binary.LittleEndian, &numChannels)
			_ = binary.Read(r, binary.LittleEndian, &sRate)
			_ = binary.Read(r, binary.LittleEndian, &byteRate)
			_ = binary.Read(r, binary.LittleEndian, &blockAlign)
			_ = binary.Read(r, binary.LittleEndian, &bitsPerSample)

			channels = numChannels
			sampleRate = int(sRate)
			bitDepth = bitsPerSample

			// Skip extra header bytes if fmt chunk > 16
			if chunkSize > 16 {
				_, _ = r.Seek(int64(chunkSize-16), 1)
			}
		case "data":
			audioData = make([]byte, chunkSize)
			_, _ = r.Read(audioData)
		default:
			_, _ = r.Seek(int64(chunkSize), 1)
		}
	}

	if channels == 0 || bitDepth != 16 || len(audioData) == 0 {
		return nil, 0, fmt.Errorf("expected 16-bit PCM audio, got channels=%d, bits=%d", channels, bitDepth)
	}

	numSamples := len(audioData) / 2
	samples = make([]int16, numSamples)
	for i := 0; i < numSamples; i++ {
		samples[i] = int16(binary.LittleEndian.Uint16(audioData[i*2 : i*2+2]))
	}

	return samples, sampleRate, nil
}

// EncodeWAV encodes 16-bit PCM mono or stereo samples into standard RIFF WAV bytes.
func EncodeWAV(samples []int16, sampleRate int, channels int) ([]byte, error) {
	if channels <= 0 {
		channels = 1
	}
	var buf bytes.Buffer

	dataSize := uint32(len(samples) * 2)
	fileSize := 36 + dataSize
	byteRate := uint32(sampleRate * channels * 2)
	blockAlign := uint16(channels * 2)

	// RIFF header
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, fileSize)
	buf.WriteString("WAVE")

	// fmt subchunk
	buf.WriteString("fmt ")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(16)) // subchunk1size (16 for PCM)
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))  // audio format (1 = PCM)
	_ = binary.Write(&buf, binary.LittleEndian, uint16(channels))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(&buf, binary.LittleEndian, byteRate)
	_ = binary.Write(&buf, binary.LittleEndian, blockAlign)
	_ = binary.Write(&buf, binary.LittleEndian, uint16(16)) // bits per sample

	// data subchunk
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, dataSize)
	for _, s := range samples {
		_ = binary.Write(&buf, binary.LittleEndian, s)
	}

	return buf.Bytes(), nil
}
