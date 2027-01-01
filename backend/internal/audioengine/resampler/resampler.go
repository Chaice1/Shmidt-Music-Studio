package resampler

import (
	"math"

	"github.com/Chaice1/Shmidt-Music-Studio/backend/internal/audioengine/model"
)

const (
	SampleRate = 44100
)

type Resampler struct {
}

func (r Resampler) Resample(w *model.Wav) {

	sizeWithoutFrame := w.Header.Size - w.Format.AudioFrameCount*w.Format.BlockAlign
	if w.Format.SampleRate != SampleRate {
		frameCount := int(float64(SampleRate) * (w.Format.Duration.Seconds()))
		samples := make([]float32, 2*frameCount)

		for i := 0; i < frameCount; i++ {
			ti := float32(float32(i) / float32(SampleRate))
			ni := ti * float32(w.Format.SampleRate)
			nPrevious := int(math.Floor(float64(ni)))
			nNext := int(math.Ceil(float64(ni)))
			k := (ni - float32(nPrevious))

			samples[2*i] = w.Samples[w.Format.ChannelsCount*nPrevious] + k*(w.Samples[w.Format.ChannelsCount*(nNext)]-w.Samples[w.Format.ChannelsCount*nPrevious])
			if w.Format.ChannelsCount == 1 {
				samples[2*i+1] = samples[2*i]
			} else {
				samples[2*i+1] = w.Samples[w.Format.ChannelsCount*nPrevious+1] + k*(w.Samples[w.Format.ChannelsCount*nNext+1]-w.Samples[w.Format.ChannelsCount*nPrevious+1])
			}

		}
		w.Format.AudioFrameCount = frameCount
		w.Samples = samples
	} else if w.Format.ChannelsCount == 1 {

		samples := make([]float32, 2*w.Format.AudioFrameCount)
		for i := range w.Samples {
			samples[2*i] = w.Samples[i]
			samples[2*i+1] = w.Samples[i]
		}
		w.Samples = samples

	}

	w.Format.ChannelsCount = 2
	w.Format.SampleRate = SampleRate
	w.Format.BlockAlign = 2 * w.Format.BitDepth / 8
	w.Format.ByteRate = w.Format.BlockAlign * w.Format.SampleRate
	w.Header.Size = w.Format.AudioFrameCount*w.Format.BlockAlign + sizeWithoutFrame

}
