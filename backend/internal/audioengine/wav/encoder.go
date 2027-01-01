package wav

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"

	"github.com/Chaice1/Shmidt-Music-Studio/backend/internal/audioengine/model"
)

type Encoder struct{}

func (e Encoder) EncodeToWav(w *model.Wav, name string) (*os.File, error) {
	file, err := os.CreateTemp("", name+"-*.wav")
	if err != nil {
		return nil, fmt.Errorf("%w: %w", model.ErrCreateWAV, err)
	}

	dataSize := w.Format.AudioFrameCount * w.Format.BlockAlign

	payload := make([]byte, 44+dataSize)

	order := binary.LittleEndian

	copy(payload[0:4], "RIFF")
	order.PutUint32(payload[4:8], uint32(len(payload)-8))
	copy(payload[8:12], "WAVE")
	copy(payload[12:16], "fmt ")
	order.PutUint32(payload[16:20], 16)
	order.PutUint16(payload[20:22], uint16(w.Format.AudioFormat))
	order.PutUint16(payload[22:24], uint16(w.Format.ChannelsCount))
	order.PutUint32(payload[24:28], uint32(w.Format.SampleRate))
	order.PutUint32(payload[28:32], uint32(w.Format.ByteRate))
	order.PutUint16(payload[32:34], uint16(w.Format.BlockAlign))
	order.PutUint16(payload[34:36], uint16(w.Format.BitDepth))
	copy(payload[36:40], "data")
	order.PutUint32(payload[40:44], uint32(dataSize))

	currentIdx := 44
	for _, sample := range w.Samples {
		roundedSample := int16(max(-32768, min(32767, (math.Round(float64(sample))))))
		order.PutUint16(payload[currentIdx:], uint16(roundedSample))
		currentIdx += 2
	}

	_, err = file.Write(payload)
	if err != nil {
		return nil, err
	}

	return file, nil
}
