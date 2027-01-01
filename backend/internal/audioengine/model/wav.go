package model

import "time"

type WawHeader struct {
	Format        string
	Size          int
	TypeAudioFile string
}
type Wav struct {
	Header  WawHeader
	Format  FmtChunkPayload
	Samples []float32
}

type FmtChunkPayload struct {
	AudioFormat     uint16
	ChannelsCount   int
	AudioFrameCount int
	SampleRate      int
	ByteRate        int
	BlockAlign      int
	BitDepth        int
	Duration        time.Duration
}
