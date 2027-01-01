package resampler

import (
	"testing"
	"time"

	"github.com/Chaice1/Shmidt-Music-Studio/backend/internal/audioengine/model"
	"github.com/stretchr/testify/assert"
)

func TestResample(t *testing.T) {

	createWav := func(channelCount, frameCount, blockAlign, sampleRate, ByteRate, bitDepth int, inputSamples []float32) *model.Wav {
		samples := make([]float32, frameCount*channelCount)
		copy(samples, inputSamples)

		return &model.Wav{
			Samples: samples,
			Format: model.FmtChunkPayload{
				AudioFormat:     1,
				ChannelsCount:   channelCount,
				AudioFrameCount: frameCount,
				SampleRate:      sampleRate,
				ByteRate:        ByteRate,
				BlockAlign:      blockAlign,
				BitDepth:        bitDepth,
				Duration:        time.Duration(float32(frameCount) / float32(sampleRate) * float32(time.Second)),
			},
			Header: model.WawHeader{
				Format:        "RIFF",
				Size:          36 + frameCount*blockAlign,
				TypeAudioFile: "WAVE",
			},
		}
	}

	testTable := []struct {
		TestName    string
		TestWav     *model.Wav
		ExpectedWav *model.Wav
	}{
		{
			TestName:    "Моно 44100 Гц, каждый сэмпл попадает в оба канала",
			TestWav:     createWav(1, 44100, 2, 44100, 88200, 16, []float32{0, 1, -1, 32767, -32768}),
			ExpectedWav: createWav(2, 44100, 4, 44100, 176400, 16, []float32{0, 0, 1, 1, -1, -1, 32767, 32767, -32768, -32768}),
		},
		{
			TestName:    "Стерео 44100 Гц, оба канала остаются без изменений",
			TestWav:     createWav(2, 44100, 4, 44100, 176400, 16, []float32{1000, -2000, 3000, -4000}),
			ExpectedWav: createWav(2, 44100, 4, 44100, 176400, 16, []float32{1000, -2000, 3000, -4000}),
		},

		{
			TestName:    "Моно 48000 Гц, полсекунды и одинаковая интерполяция в обоих каналах",
			TestWav:     createWav(1, 24000, 2, 48000, 96000, 16, []float32{0, 1470}),
			ExpectedWav: createWav(2, 22050, 4, 44100, 176400, 16, []float32{0, 0, 1340, 1340}),
		},
		{
			TestName:    "Стерео 48000 Гц, сигнал слева не попадает вправо",
			TestWav:     createWav(2, 24000, 4, 48000, 192000, 16, []float32{1000, 0, -1470, 0}),
			ExpectedWav: createWav(2, 22050, 4, 44100, 176400, 16, []float32{1000, 0, -1340, 0}),
		},
	}
	resampler := Resampler{}
	for _, tt := range testTable {
		t.Run(tt.TestName, func(t *testing.T) {

			resampler.Resample(tt.TestWav)
			assert.Equal(t, tt.ExpectedWav, tt.TestWav)
		})
	}
}
