package wav

import (
	"io"
	"os"
	"testing"
	"time"

	"github.com/Chaice1/Shmidt-Music-Studio/backend/internal/audioengine/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncodeToWav_CreateFileError(t *testing.T) {
	TestName := "Недопустимый разделитель пути в имени файла"
	ExpectedError := model.ErrCreateWAV

	t.Run(TestName, func(t *testing.T) {
		encoder := Encoder{}
		file, err := encoder.EncodeToWav(&model.Wav{}, "invalid/name")
		assert.Nil(t, file)
		assert.ErrorIs(t, err, ExpectedError)
	})
}

func TestEncodeToWav_RoundTrip(t *testing.T) {

	header := model.WawHeader{Format: "RIFF", Size: 44, TypeAudioFile: "WAVE"}
	format := model.FmtChunkPayload{
		AudioFormat:     1,
		ChannelsCount:   2,
		AudioFrameCount: 2,
		SampleRate:      44100,
		ByteRate:        176400,
		BlockAlign:      4,
		BitDepth:        16,
		Duration:        2 * time.Second / 44100,
	}

	test := struct {
		TestName    string
		TestWav     *model.Wav
		ExpectedWav *model.Wav
	}{
		TestName: "Округление и ограничение амплитуды при записи PCM 16 бит",
		TestWav: &model.Wav{
			Header:  header,
			Format:  format,
			Samples: []float32{1000.4, -1.6, 45000, -50000},
		},
		ExpectedWav: &model.Wav{
			Header:  header,
			Format:  format,
			Samples: []float32{1000, -2, 32767, -32768},
		},
	}
	encoder := Encoder{}
	parser := Parser{}

	file, err := encoder.EncodeToWav(test.TestWav, "testFile")
	require.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, file.Close())
		assert.NoError(t, os.Remove(file.Name()))
	})

	_, err = file.Seek(0, io.SeekStart)
	require.NoError(t, err)
	resWav, err := parser.ParseWav(file)
	require.NoError(t, err)

	assert.Equal(t, test.ExpectedWav, resWav)
}
