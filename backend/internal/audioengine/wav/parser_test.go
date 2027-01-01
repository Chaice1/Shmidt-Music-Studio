package wav

import (
	"encoding/binary"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/Chaice1/Shmidt-Music-Studio/backend/internal/audioengine/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParsingWav(t *testing.T) {
	createTestData := func(format, channels, sampleRate, bitDepth, frames int) []byte {
		blockAlign := channels * bitDepth / 8
		dataSize := frames * blockAlign
		payload := make([]byte, 44+dataSize+dataSize%2)
		order := binary.LittleEndian

		copy(payload[0:4], "RIFF")
		order.PutUint32(payload[4:8], uint32(len(payload)-8))
		copy(payload[8:12], "WAVE")
		copy(payload[12:16], "fmt ")
		order.PutUint32(payload[16:20], 16)
		order.PutUint16(payload[20:22], uint16(format))
		order.PutUint16(payload[22:24], uint16(channels))
		order.PutUint32(payload[24:28], uint32(sampleRate))
		order.PutUint32(payload[28:32], uint32(sampleRate*blockAlign))
		order.PutUint16(payload[32:34], uint16(blockAlign))
		order.PutUint16(payload[34:36], uint16(bitDepth))
		copy(payload[36:40], "data")
		order.PutUint32(payload[40:44], uint32(dataSize))
		return payload
	}

	mono := createTestData(1, 1, 44100, 16, 44100)
	copy(mono[44:], "\x00\x00\x01\x00\xff\xff\xff\x7f\x00\x80")
	monoSamples := make([]float32, 44100)
	copy(monoSamples, []float32{0, 1, -1, 32767, -32768})

	junk := []byte("JUNK\x03\x00\x00\x00abc\x00")
	monoWithJunk := make([]byte, 0, len(mono)+len(junk))
	monoWithJunk = append(monoWithJunk, mono[:36]...)
	monoWithJunk = append(monoWithJunk, junk...)
	monoWithJunk = append(monoWithJunk, mono[36:]...)
	binary.LittleEndian.PutUint32(monoWithJunk[4:8], uint32(len(monoWithJunk)-8))

	stereo := createTestData(1, 2, 48000, 16, 24000)
	copy(stereo[44:], "\xe8\x03\x30\xf8\xb8\x0b\x60\xf0")
	stereoSamples := make([]float32, 48000)
	copy(stereoSamples, []float32{1000, -2000, 3000, -4000})

	testTable := []struct {
		TestName      string
		Payload       []byte
		ExpectedWav   *model.Wav
		ExpectedError error
	}{
		{
			TestName:      "Короткий заголовок",
			Payload:       []byte("RIFF"),
			ExpectedError: model.ErrTruncatedWAV,
		},
		{
			TestName:      "Формат файла не WAVE",
			Payload:       []byte("RIFF\x04\x00\x00\x00AVI "),
			ExpectedError: model.ErrInvalidWAVHeader,
		},
		{
			TestName:      "Неверное имя чанка",
			Payload:       []byte("RIFF\x0e\x00\x00\x00WAVE\x00BAD\x02\x00\x00\x00ab"),
			ExpectedError: model.ErrUnsupportedChunk,
		},
		{
			TestName: "Размер data больше оставшихся байт",
			Payload: []byte("RIFF\x26\x00\x00\x00WAVE" +
				"fmt \x10\x00\x00\x00\x01\x00\x01\x00\x44\xac\x00\x00\x88\x58\x01\x00\x02\x00\x10\x00" +
				"data\x04\x00\x00\x00\xe8\x03"),
			ExpectedError: model.ErrInvalidChunkSize,
		},
		{
			TestName:      "Пустой чанк data",
			Payload:       createTestData(1, 1, 44100, 16, 0),
			ExpectedError: model.ErrInvalidChunkSize,
		},
		{
			TestName: "Успешное чтение WAV",
			Payload: []byte("RIFF\x28\x00\x00\x00WAVE" +
				"fmt \x10\x00\x00\x00\x01\x00\x01\x00\x44\xac\x00\x00\x88\x58\x01\x00\x02\x00\x10\x00" +
				"data\x04\x00\x00\x00\xe8\x03\x18\xfc"),
			ExpectedWav: &model.Wav{
				Header: model.WawHeader{
					Format:        "RIFF",
					Size:          40,
					TypeAudioFile: "WAVE",
				},
				Format: model.FmtChunkPayload{
					AudioFormat:     1,
					ChannelsCount:   1,
					AudioFrameCount: 2,
					SampleRate:      44100,
					ByteRate:        88200,
					BlockAlign:      2,
					BitDepth:        16,
					Duration:        2 * time.Second / 44100,
				},
				Samples: []float32{1000, -1000},
			},
		},
		{
			TestName: "Моно PCM 16 бит, 44100 Гц, 1 секунда",
			Payload:  mono,
			ExpectedWav: &model.Wav{
				Header: model.WawHeader{Format: "RIFF", Size: 88236, TypeAudioFile: "WAVE"},
				Format: model.FmtChunkPayload{
					AudioFormat:     1,
					ChannelsCount:   1,
					AudioFrameCount: 44100,
					SampleRate:      44100,
					ByteRate:        88200,
					BlockAlign:      2,
					BitDepth:        16,
					Duration:        time.Second,
				},
				Samples: monoSamples,
			},
		},
		{
			TestName: "Служебный чанк JUNK между fmt и data",
			Payload:  monoWithJunk,
			ExpectedWav: &model.Wav{
				Header: model.WawHeader{Format: "RIFF", Size: 88248, TypeAudioFile: "WAVE"},
				Format: model.FmtChunkPayload{
					AudioFormat:     1,
					ChannelsCount:   1,
					AudioFrameCount: 44100,
					SampleRate:      44100,
					ByteRate:        88200,
					BlockAlign:      2,
					BitDepth:        16,
					Duration:        time.Second,
				},
				Samples: monoSamples,
			},
		},
		{
			TestName: "Стерео PCM 16 бит, 48000 Гц, полсекунды",
			Payload:  stereo,
			ExpectedWav: &model.Wav{
				Header: model.WawHeader{Format: "RIFF", Size: 96036, TypeAudioFile: "WAVE"},
				Format: model.FmtChunkPayload{
					AudioFormat:     1,
					ChannelsCount:   2,
					AudioFrameCount: 24000,
					SampleRate:      48000,
					ByteRate:        192000,
					BlockAlign:      4,
					BitDepth:        16,
					Duration:        500 * time.Millisecond,
				},
				Samples: stereoSamples,
			},
		},
		{
			TestName:      "PCM 8 бит",
			Payload:       createTestData(1, 1, 44100, 8, 2),
			ExpectedError: model.ErrUnsupportedFormat,
		},
		{
			TestName:      "PCM 24 бита",
			Payload:       createTestData(1, 1, 44100, 24, 2),
			ExpectedError: model.ErrUnsupportedFormat,
		},
		{
			TestName:      "IEEE Float 32 бита",
			Payload:       createTestData(3, 1, 44100, 32, 2),
			ExpectedError: model.ErrUnsupportedFormat,
		},
		{
			TestName:      "PCM 16 бит, 96000 Гц",
			Payload:       createTestData(1, 1, 96000, 16, 2),
			ExpectedError: model.ErrUnsupportedFormat,
		},
		{
			TestName:      "Шесть каналов",
			Payload:       createTestData(1, 6, 48000, 16, 2),
			ExpectedError: model.ErrUnsupportedFormat,
		},
		{
			TestName:      "Размер RIFF больше файла",
			Payload:       []byte("RIFF\x28\x00\x00\x00WAVE"),
			ExpectedError: model.ErrTruncatedWAV,
		},
		{
			TestName: "Ровно 30 секунд",
			Payload:  createTestData(1, 1, 44100, 16, 30*44100),
			ExpectedWav: &model.Wav{
				Header: model.WawHeader{Format: "RIFF", Size: 2646036, TypeAudioFile: "WAVE"},
				Format: model.FmtChunkPayload{
					AudioFormat:     1,
					ChannelsCount:   1,
					AudioFrameCount: 30 * 44100,
					SampleRate:      44100,
					ByteRate:        88200,
					BlockAlign:      2,
					BitDepth:        16,
					Duration:        30 * time.Second,
				},
				Samples: make([]float32, 30*44100),
			},
		},
		{
			TestName:      "На один кадр длиннее 30 секунд",
			Payload:       createTestData(1, 1, 44100, 16, 30*44100+1),
			ExpectedError: model.ErrAudioTooLong,
		},
	}

	p := Parser{}
	for _, tt := range testTable {
		t.Run(tt.TestName, func(t *testing.T) {
			file, err := os.CreateTemp(t.TempDir(), "test")
			require.NoError(t, err)
			t.Cleanup(func() {
				require.NoError(t, file.Close())
			})
			_, err = file.Write(tt.Payload)
			require.NoError(t, err)
			_, err = file.Seek(0, 0)
			require.NoError(t, err)
			wav, err := p.ParseWav(file)
			t.Log(wav, tt.ExpectedWav)
			if tt.ExpectedError != nil {
				assert.ErrorIs(t, err, tt.ExpectedError)
				return
			}

			require.NoError(t, err)
			require.True(t, reflect.DeepEqual(wav, tt.ExpectedWav))

		})
	}

	createWavFile := func(t *testing.T, payload []byte) *os.File {
		t.Helper()
		file, err := os.CreateTemp(t.TempDir(), "test-*.wav")
		require.NoError(t, err)
		t.Cleanup(func() {
			require.NoError(t, file.Close())
		})
		_, err = file.Write(payload)
		require.NoError(t, err)
		_, err = file.Seek(0, 0)
		require.NoError(t, err)
		return file
	}

	t.Run("Текстовый файл с расширением .wav", func(t *testing.T) {
		file := createWavFile(t, []byte("Обычный текстовый файл"))
		_, err := p.ParseWav(file)
		require.ErrorIs(t, err, model.ErrInvalidWAVHeader)
	})

	t.Run("Чтение исправного WAV сразу после ошибки", func(t *testing.T) {
		empty := createWavFile(t, createTestData(1, 1, 44100, 16, 0))
		valid := createWavFile(t, mono)

		_, err := p.ParseWav(empty)
		require.ErrorIs(t, err, model.ErrInvalidChunkSize)

		wav, err := p.ParseWav(valid)
		require.NoError(t, err)
		require.Equal(t, time.Second, wav.Format.Duration)
		require.Equal(t, monoSamples, wav.Samples)
	})
}
