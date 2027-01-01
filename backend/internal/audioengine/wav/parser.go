package wav

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/Chaice1/Shmidt-Music-Studio/backend/internal/audioengine/model"
)

type Parser struct {
}

func (p Parser) ParseWav(file *os.File) (*model.Wav, error) {

	bytes, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	var header model.WawHeader
	if len(bytes) < 12 {
		return nil, fmt.Errorf("%w: header has %d bytes, need 12", model.ErrTruncatedWAV, len(bytes))
	}
	header.Format = string(bytes[0:4])
	header.Size = int(binary.LittleEndian.Uint32(bytes[4:8]))
	header.TypeAudioFile = string(bytes[8:12])
	if header.Format != "RIFF" || header.TypeAudioFile != "WAVE" {
		return nil, fmt.Errorf("%w: expected RIFF and WAVE, got %q and %q", model.ErrInvalidWAVHeader, header.Format, header.TypeAudioFile)
	}

	if header.Size > len(bytes)-8 {
		return nil, fmt.Errorf("%w: RIFF declares %d bytes, got %d", model.ErrTruncatedWAV, header.Size, len(bytes)-8)
	}

	currentIdx := 12

	wav := &model.Wav{Header: header}
	seen := map[string]struct{}{}

	for currentIdx+8 <= len(bytes) {
		chunkName := string(bytes[currentIdx : currentIdx+4])
		chunkSize := uint64(binary.LittleEndian.Uint32(bytes[currentIdx+4 : currentIdx+8]))

		if _, ok := seen[chunkName]; ok {
			return nil, fmt.Errorf("%w: %q", model.ErrDuplicateChunk, chunkName)
		}
		seen[chunkName] = struct{}{}

		payloadStart := currentIdx + 8
		sizeWithPadding := chunkSize + chunkSize%2
		if sizeWithPadding > uint64(len(bytes)-payloadStart) {
			return nil, fmt.Errorf("%w: chunk %q, size %d bytes", model.ErrInvalidChunkSize, chunkName, chunkSize)
		}

		if err := VaildateAudioData(wav, chunkName, bytes[payloadStart:payloadStart+int(chunkSize)]); err != nil {
			return nil, err
		}
		currentIdx = payloadStart + int(sizeWithPadding)
	}

	if currentIdx != len(bytes) {
		return nil, fmt.Errorf("%w: incomplete chunk header", model.ErrTruncatedWAV)
	}
	for _, name := range []string{"fmt ", "data"} {
		if _, ok := seen[name]; !ok {
			return nil, fmt.Errorf("%w: %q", model.ErrMissingChunk, name)
		}
	}
	if len(wav.Samples)%wav.Format.ChannelsCount != 0 {
		return nil, fmt.Errorf("%w: incomplete audio frame in data chunk", model.ErrInvalidChunkSize)
	}

	wav.Format.AudioFrameCount = len(wav.Samples) / wav.Format.ChannelsCount
	audioDuration := float64(wav.Format.AudioFrameCount) / float64(wav.Format.SampleRate)
	if audioDuration > 30 {
		return nil, fmt.Errorf("%w: %.6f seconds", model.ErrAudioTooLong, audioDuration)
	}

	wav.Format.Duration = time.Duration(audioDuration * float64(time.Second))
	return wav, nil

}

func VaildateAudioData(wav *model.Wav, chunkName string, payload []byte) error {
	switch chunkName {
	case "fmt ":
		if len(payload) < 16 {
			return fmt.Errorf("%w: fmt chunk needs at least 16 bytes", model.ErrInvalidChunkSize)
		}

		format := model.FmtChunkPayload{
			AudioFormat:   binary.LittleEndian.Uint16(payload[0:2]),
			ChannelsCount: int(binary.LittleEndian.Uint16(payload[2:4])),
			SampleRate:    int(binary.LittleEndian.Uint32(payload[4:8])),
			ByteRate:      int(binary.LittleEndian.Uint32(payload[8:12])),
			BlockAlign:    int(binary.LittleEndian.Uint16(payload[12:14])),
			BitDepth:      int(binary.LittleEndian.Uint16(payload[14:16])),
		}

		if format.AudioFormat != 1 || format.BitDepth != 16 ||
			(format.ChannelsCount != 1 && format.ChannelsCount != 2) ||
			(format.SampleRate != 44100 && format.SampleRate != 48000) {
			return fmt.Errorf("%w: code %d, %d bits, %d channels, %d Hz", model.ErrUnsupportedFormat,
				format.AudioFormat, format.BitDepth, format.ChannelsCount, format.SampleRate)
		}
		if format.BlockAlign != format.ChannelsCount*2 || format.ByteRate != format.SampleRate*format.BlockAlign {
			return fmt.Errorf("%w: inconsistent byte rate or block alignment", model.ErrInvalidWAVHeader)
		}
		wav.Format = format

	case "data":
		if len(payload) == 0 || len(payload)%2 != 0 {
			return fmt.Errorf("%w: data chunk must contain complete 16-bit samples", model.ErrInvalidChunkSize)
		}
		wav.Samples = make([]float32, len(payload)/2)
		for i := range wav.Samples {
			wav.Samples[i] = float32(int16(binary.LittleEndian.Uint16(payload[i*2 : i*2+2])))
		}

	default:
		if len(chunkName) != 4 {
			return fmt.Errorf("%w: invalid name %q", model.ErrUnsupportedChunk, chunkName)
		}
		for _, character := range chunkName {
			if character < ' ' || character > '~' {
				return fmt.Errorf("%w: invalid name %q", model.ErrUnsupportedChunk, chunkName)
			}
		}
	}

	return nil

}
