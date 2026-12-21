package parity

import "encoding/binary"

// Lesson 5: reel hashes, LOD scaling, TMB1 batches and 0xAC / 0xAD frames.

const (
	OpCinemaStream       = 0xAC
	OpCinemaLodPhaser    = 0xAD
	Tmb1HeaderBytes      = 6
	Tmb1EntryHeaderBytes = 10
	OpAcHeaderBytes      = 20
	OpAdBytes            = 8
	Tmb1MaxEntries       = 48
)

// LodPhaserRequest is the 8-byte 0xAD message.
type LodPhaserRequest struct {
	LodTier  uint8
	SegIdx   uint16
	ReelHash uint8
	Flags    uint8
	ReelID   uint16
}

// Tmb1EntryHeader is the 10-byte header in front of each batch payload.
type Tmb1EntryHeader struct {
	ReelID     uint16
	ReelHash   uint8
	LodTier    uint8
	SegIdx     uint16
	PayloadLen uint32
}

// ComputeReelHash8 is the rolling *31 hash, never 0.
func ComputeReelHash8(stem []byte) uint8 {
	var h uint8
	for _, b := range stem {
		h = h*31 + b
	}
	if h == 0 {
		return 1
	}
	return h
}

// ComputeReelID16 is the folded FNV-1a id, in 1..65534.
func ComputeReelID16(stem []byte) uint16 {
	h := uint32(2166136261)
	for _, b := range stem {
		h ^= uint32(b)
		h *= 16777619
	}
	id := uint16((h ^ (h >> 16)) & 0xFFFF)
	if id == 0 || id == 0xFFFF {
		return 1
	}
	return id
}

// ScaleMvForLod shifts a signed Q6.1 motion vector down by lod (0..3).
func ScaleMvForLod(mv int8, lod uint8) int8 { return mv >> (lod & 3) }

// EncodeLodPhaser writes the 8-byte 0xAD request.
func EncodeLodPhaser(r LodPhaserRequest, out []byte) bool {
	if len(out) < OpAdBytes {
		return false
	}
	out[0] = OpCinemaLodPhaser
	out[1] = r.LodTier & 0x03
	binary.LittleEndian.PutUint16(out[2:4], r.SegIdx)
	out[4] = r.ReelHash
	out[5] = r.Flags
	binary.LittleEndian.PutUint16(out[6:8], r.ReelID)
	return true
}

// DecodeLodPhaser reads the 8-byte 0xAD request.
func DecodeLodPhaser(buf []byte) (LodPhaserRequest, bool) {
	if len(buf) < OpAdBytes || buf[0] != OpCinemaLodPhaser {
		return LodPhaserRequest{}, false
	}
	return LodPhaserRequest{
		LodTier:  buf[1] & 0x03,
		SegIdx:   binary.LittleEndian.Uint16(buf[2:4]),
		ReelHash: buf[4],
		Flags:    buf[5],
		ReelID:   binary.LittleEndian.Uint16(buf[6:8]),
	}, true
}

// WriteTmb1Header writes the 6-byte batch header.
func WriteTmb1Header(count uint16, out []byte) bool {
	if len(out) < Tmb1HeaderBytes {
		return false
	}
	copy(out[0:4], "TMB1")
	binary.LittleEndian.PutUint16(out[4:6], count)
	return true
}

// AppendTmb1Entry writes one entry at out[off:] and returns the next offset, or -1.
func AppendTmb1Entry(e Tmb1EntryHeader, payload []byte, out []byte, off int) int {
	if off < 0 || int(e.PayloadLen) != len(payload) || off+Tmb1EntryHeaderBytes+len(payload) > len(out) {
		return -1
	}
	le := binary.LittleEndian
	le.PutUint16(out[off:off+2], e.ReelID)
	out[off+2] = e.ReelHash
	out[off+3] = e.LodTier & 0x03
	le.PutUint16(out[off+4:off+6], e.SegIdx)
	le.PutUint32(out[off+6:off+10], e.PayloadLen)
	copy(out[off+Tmb1EntryHeaderBytes:], payload)
	return off + Tmb1EntryHeaderBytes + len(payload)
}

// WriteOpAcHeader writes the 20-byte 0xAC stream header.
func WriteOpAcHeader(lod, fps, reelHash uint8, segIdx, totalSegs uint32, timestampMs uint64, out []byte) bool {
	if len(out) < OpAcHeaderBytes {
		return false
	}
	le := binary.LittleEndian
	out[0] = OpCinemaStream
	out[1] = 0x42 | ((lod & 0x03) << 2)
	out[2] = fps
	out[3] = reelHash
	le.PutUint32(out[4:8], segIdx)
	le.PutUint32(out[8:12], totalSegs)
	le.PutUint64(out[12:20], timestampMs)
	return true
}
