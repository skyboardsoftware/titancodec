// Package parity is a byte-exact Go mirror of the five TitanCodec (TCOD) lesson
// crates in rattle/examples/tcod_lesson_*. It is the cross-OS reference: the
// verified Rattle core builds on x86-64 Linux, and this mirror runs on
// Windows, Linux and macOS with the same wire bytes.
//
// Every function works on caller-owned slices and allocates nothing.
package parity

import (
	"encoding/binary"
	"hash/crc32"
)

// Lesson 1: 16-byte TCOD v3.1 segment header.

const (
	TCODHeaderBytes = 16
	TCODVersionV31  = 0x31
)

// TcodHeader is the decoded 16-byte segment header.
type TcodHeader struct {
	Version   uint8
	FPS       uint8
	SegIdx    uint16
	TotalSegs uint16
	Flags     uint16
	AdpcmLen  uint32
}

// TcodError says why a TCOD header was rejected.
type TcodError uint8

const (
	TcodOK TcodError = iota
	TcodTruncatedHeader
	TcodBadMagic
	TcodUnsupportedVersion
	TcodZeroFPS
)

// EncodeTCODHeader writes h into out[0:16]. It reports false if out is short.
func EncodeTCODHeader(h TcodHeader, out []byte) bool {
	if len(out) < TCODHeaderBytes {
		return false
	}
	copy(out[0:4], "TCOD")
	out[4] = h.Version
	out[5] = h.FPS
	binary.LittleEndian.PutUint16(out[6:8], h.SegIdx)
	binary.LittleEndian.PutUint16(out[8:10], h.TotalSegs)
	binary.LittleEndian.PutUint16(out[10:12], h.Flags)
	binary.LittleEndian.PutUint32(out[12:16], h.AdpcmLen)
	return true
}

// DecodeTCODHeader parses the header at the start of buf.
func DecodeTCODHeader(buf []byte) (TcodHeader, TcodError) {
	if len(buf) < TCODHeaderBytes {
		return TcodHeader{}, TcodTruncatedHeader
	}
	if buf[0] != 'T' || buf[1] != 'C' || buf[2] != 'O' || buf[3] != 'D' {
		return TcodHeader{}, TcodBadMagic
	}
	if buf[4] != TCODVersionV31 {
		return TcodHeader{}, TcodUnsupportedVersion
	}
	if buf[5] == 0 {
		return TcodHeader{}, TcodZeroFPS
	}
	return TcodHeader{
		Version:   buf[4],
		FPS:       buf[5],
		SegIdx:    binary.LittleEndian.Uint16(buf[6:8]),
		TotalSegs: binary.LittleEndian.Uint16(buf[8:10]),
		Flags:     binary.LittleEndian.Uint16(buf[10:12]),
		AdpcmLen:  binary.LittleEndian.Uint32(buf[12:16]),
	}, TcodOK
}

// LodTier returns bits 12..13 of the flags word.
func LodTier(flags uint16) uint8 { return uint8((flags >> 12) & 0x03) }

// TileSizeForLod returns 32, 16, 8 or 4 for lod 0..3.
func TileSizeForLod(lod uint8) uint8 { return 32 >> (lod & 3) }

// Lesson 2: 64-byte TM32 container header and seek table.

const (
	TM32HeaderBytes    = 64
	TM32SeekEntryBytes = 8
)

// Tm32Header is the decoded 64-byte container header.
type Tm32Header struct {
	TotalSegs       uint32
	TotalFrames     uint32
	HeaderSize      uint16
	ContainerFlags  uint16
	Width           uint16
	Height          uint16
	FPS             uint8
	CodecVersion    uint8
	CodecFlags      uint16
	AudioSampleRate uint16
	AudioChannels   uint8
	AudioBits       uint8
	DurationMs      uint32
	PosterTimeMs    uint32
	PosterOffset    uint32
	PosterLen       uint32
	IcoOffset       uint32
	IcoLen          uint32
	SegTableOffset  uint32
	DataStartOffset uint32
	HeaderCRC32     uint32
}

// SeekEntry is one 8-byte seek table record.
type SeekEntry struct {
	FileOffset uint32
	PayloadLen uint32
}

// Tm32Error says why a container header or seek entry was rejected.
type Tm32Error uint8

const (
	Tm32OK Tm32Error = iota
	Tm32TruncatedContainer
	Tm32BadMagic
	Tm32BadHeaderSize
	Tm32BadCrc32
	Tm32InvalidLayoutBounds
	Tm32SegmentOutOfRange
)

// EncodeTM32Header writes h into out[0:64], stamps the CRC32 at [60:64] and returns it.
func EncodeTM32Header(h Tm32Header, out []byte) (uint32, bool) {
	if len(out) < TM32HeaderBytes {
		return 0, false
	}
	copy(out[0:4], "TM32")
	le := binary.LittleEndian
	le.PutUint32(out[4:8], h.TotalSegs)
	le.PutUint32(out[8:12], h.TotalFrames)
	le.PutUint16(out[12:14], 64)
	le.PutUint16(out[14:16], h.ContainerFlags)
	le.PutUint16(out[16:18], h.Width)
	le.PutUint16(out[18:20], h.Height)
	out[20] = h.FPS
	out[21] = h.CodecVersion
	le.PutUint16(out[22:24], h.CodecFlags)
	le.PutUint16(out[24:26], h.AudioSampleRate)
	out[26] = h.AudioChannels
	out[27] = h.AudioBits
	le.PutUint32(out[28:32], h.DurationMs)
	le.PutUint32(out[32:36], h.PosterTimeMs)
	le.PutUint32(out[36:40], h.PosterOffset)
	le.PutUint32(out[40:44], h.PosterLen)
	le.PutUint32(out[44:48], h.IcoOffset)
	le.PutUint32(out[48:52], h.IcoLen)
	le.PutUint32(out[52:56], h.SegTableOffset)
	le.PutUint32(out[56:60], h.DataStartOffset)
	crc := crc32.ChecksumIEEE(out[0:60])
	le.PutUint32(out[60:64], crc)
	return crc, true
}

// ValidateTM32Layout checks the monotonic region chain with 64-bit sums.
func ValidateTM32Layout(h Tm32Header, fileLen uint64) bool {
	pOff := uint64(h.PosterOffset)
	pEnd := pOff + uint64(h.PosterLen)
	iOff := uint64(h.IcoOffset)
	iEnd := iOff + uint64(h.IcoLen)
	stOff := uint64(h.SegTableOffset)
	stEnd := stOff + uint64(h.TotalSegs)*8
	dOff := uint64(h.DataStartOffset)
	return pOff >= 64 && pEnd <= iOff && iEnd <= stOff && stEnd <= dOff && dOff <= fileLen
}

// DecodeTM32Header parses, CRC-checks and layout-checks the header at buf[0:64].
func DecodeTM32Header(buf []byte, fileLen uint64) (Tm32Header, Tm32Error) {
	if len(buf) < TM32HeaderBytes {
		return Tm32Header{}, Tm32TruncatedContainer
	}
	if string(buf[0:4]) != "TM32" {
		return Tm32Header{}, Tm32BadMagic
	}
	le := binary.LittleEndian
	if le.Uint16(buf[12:14]) != 64 {
		return Tm32Header{}, Tm32BadHeaderSize
	}
	stored := le.Uint32(buf[60:64])
	if stored != crc32.ChecksumIEEE(buf[0:60]) {
		return Tm32Header{}, Tm32BadCrc32
	}
	h := Tm32Header{
		TotalSegs:       le.Uint32(buf[4:8]),
		TotalFrames:     le.Uint32(buf[8:12]),
		HeaderSize:      64,
		ContainerFlags:  le.Uint16(buf[14:16]),
		Width:           le.Uint16(buf[16:18]),
		Height:          le.Uint16(buf[18:20]),
		FPS:             buf[20],
		CodecVersion:    buf[21],
		CodecFlags:      le.Uint16(buf[22:24]),
		AudioSampleRate: le.Uint16(buf[24:26]),
		AudioChannels:   buf[26],
		AudioBits:       buf[27],
		DurationMs:      le.Uint32(buf[28:32]),
		PosterTimeMs:    le.Uint32(buf[32:36]),
		PosterOffset:    le.Uint32(buf[36:40]),
		PosterLen:       le.Uint32(buf[40:44]),
		IcoOffset:       le.Uint32(buf[44:48]),
		IcoLen:          le.Uint32(buf[48:52]),
		SegTableOffset:  le.Uint32(buf[52:56]),
		DataStartOffset: le.Uint32(buf[56:60]),
		HeaderCRC32:     stored,
	}
	if !ValidateTM32Layout(h, fileLen) {
		return Tm32Header{}, Tm32InvalidLayoutBounds
	}
	return h, Tm32OK
}

// ReadSeekEntryO1 reads seek entry segIdx of the container in fileBuf.
func ReadSeekEntryO1(fileBuf []byte, h Tm32Header, segIdx uint32) (SeekEntry, Tm32Error) {
	if segIdx >= h.TotalSegs {
		return SeekEntry{}, Tm32SegmentOutOfRange
	}
	off := uint64(h.SegTableOffset) + uint64(segIdx)*8
	if off+8 > uint64(len(fileBuf)) {
		return SeekEntry{}, Tm32TruncatedContainer
	}
	return SeekEntry{
		FileOffset: binary.LittleEndian.Uint32(fileBuf[off : off+4]),
		PayloadLen: binary.LittleEndian.Uint32(fileBuf[off+4 : off+8]),
	}, Tm32OK
}
