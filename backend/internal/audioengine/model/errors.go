package model

import "errors"

var (
	ErrTruncatedWAV      = errors.New("truncated WAV")
	ErrInvalidWAVHeader  = errors.New("invalid WAV header")
	ErrUnsupportedChunk  = errors.New("unsupported WAV chunk")
	ErrInvalidChunkSize  = errors.New("invalid WAV chunk size")
	ErrDuplicateChunk    = errors.New("duplicate WAV chunk")
	ErrMissingChunk      = errors.New("missing WAV chunk")
	ErrUnsupportedFormat = errors.New("unsupported WAV audio format")
	ErrAudioTooLong      = errors.New("WAV duration exceeds 30 seconds")
	ErrCreateWAV         = errors.New("failed to create WAV file")
)
