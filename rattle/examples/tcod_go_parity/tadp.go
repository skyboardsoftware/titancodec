package parity

import "encoding/binary"

// Lesson 3: TADP v1.1 header and 4-bit IMA-ADPCM.

const (
	TadpHeaderBytes = 12
	TadpSampleRate  = 16000
	ImaStepMaxIndex = 88
)

var imaIndexTable = [16]int{-1, -1, -1, -1, 2, 4, 6, 8, -1, -1, -1, -1, 2, 4, 6, 8}

var imaStepTable = [89]int{
	7, 8, 9, 10, 11, 12, 13, 14, 16, 17,
	19, 21, 23, 25, 28, 31, 34, 37, 41, 45,
	50, 55, 60, 66, 73, 80, 88, 97, 107, 118,
	130, 143, 157, 173, 190, 209, 230, 253, 279, 307,
	337, 371, 408, 449, 494, 544, 598, 658, 724, 796,
	876, 963, 1060, 1166, 1282, 1411, 1552, 1707, 1878, 2066,
	2272, 2499, 2749, 3024, 3327, 3660, 4026, 4428, 4871, 5358,
	5894, 6484, 7132, 7845, 8630, 9493, 10442, 11487, 12635, 13899,
	15289, 16818, 18500, 20350, 22385, 24623, 27086, 29794, 32767,
}

// AdpcmState is the predictor and step index carried between samples and segments.
type AdpcmState struct {
	Predictor int16
	StepIndex uint8
}

// TadpHeader is the decoded 12-byte TADP v1.1 header.
type TadpHeader struct {
	SampleRate   uint16
	NumSamples   uint16
	StemCount    uint8
	InitialState AdpcmState
}

// TadpError says why a TADP block was rejected.
type TadpError uint8

const (
	TadpOK TadpError = iota
	TadpTruncatedHeader
	TadpBadMagic
	TadpBadStepIndex
	TadpBadStemCount
	TadpTruncatedPayload
	TadpOutputTooSmall
)

func clampI16(v int) int16 {
	if v > 32767 {
		return 32767
	}
	if v < -32768 {
		return -32768
	}
	return int16(v)
}

func clampStepIndex(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 88 {
		return 88
	}
	return uint8(v)
}

// advance applies the decoder reconstruction for nibble, shared by encoder and decoder.
func advance(nibble uint8, s AdpcmState) (int16, AdpcmState) {
	step := imaStepTable[s.StepIndex]
	vpdiff := step >> 3
	if nibble&4 != 0 {
		vpdiff += step
	}
	if nibble&2 != 0 {
		vpdiff += step >> 1
	}
	if nibble&1 != 0 {
		vpdiff += step >> 2
	}
	raw := int(s.Predictor) + vpdiff
	if nibble&8 != 0 {
		raw = int(s.Predictor) - vpdiff
	}
	pred := clampI16(raw)
	next := clampStepIndex(int(s.StepIndex) + imaIndexTable[nibble&0x0F])
	return pred, AdpcmState{Predictor: pred, StepIndex: next}
}

// EncodeAdpcmNibble encodes one PCM16 sample. s.StepIndex must be <= 88.
func EncodeAdpcmNibble(sample int16, s AdpcmState) (uint8, AdpcmState) {
	step := imaStepTable[s.StepIndex]
	diff := int(sample) - int(s.Predictor)
	var nibble uint8
	if diff < 0 {
		nibble = 8
		diff = -diff
	}
	if diff >= step {
		nibble |= 4
		diff -= step
	}
	if diff >= step>>1 {
		nibble |= 2
		diff -= step >> 1
	}
	if diff >= step>>2 {
		nibble |= 1
	}
	_, next := advance(nibble, s)
	return nibble, next
}

// DecodeAdpcmNibble reconstructs one sample. nibble <= 15 and s.StepIndex <= 88.
func DecodeAdpcmNibble(nibble uint8, s AdpcmState) (int16, AdpcmState) {
	return advance(nibble&0x0F, s)
}

// PackedNibbleBytes is (n + 1) / 2.
func PackedNibbleBytes(n int) int { return (n + 1) / 2 }

// EncodeTadpHeader writes the 12-byte header into out[0:12].
func EncodeTadpHeader(h TadpHeader, out []byte) bool {
	if len(out) < TadpHeaderBytes {
		return false
	}
	copy(out[0:4], "TADP")
	binary.LittleEndian.PutUint16(out[4:6], h.SampleRate)
	binary.LittleEndian.PutUint16(out[6:8], h.NumSamples)
	out[8] = h.StemCount
	out[9] = 0x80 | (h.InitialState.StepIndex & 0x7F)
	binary.LittleEndian.PutUint16(out[10:12], uint16(h.InitialState.Predictor))
	return true
}

// DecodeTadpHeader parses the header at buf[0:12].
func DecodeTadpHeader(buf []byte) (TadpHeader, TadpError) {
	if len(buf) < TadpHeaderBytes {
		return TadpHeader{}, TadpTruncatedHeader
	}
	if string(buf[0:4]) != "TADP" {
		return TadpHeader{}, TadpBadMagic
	}
	step := buf[9] & 0x7F
	if step > ImaStepMaxIndex {
		return TadpHeader{}, TadpBadStepIndex
	}
	if buf[8] == 0 || buf[8] > 4 {
		return TadpHeader{}, TadpBadStemCount
	}
	return TadpHeader{
		SampleRate: binary.LittleEndian.Uint16(buf[4:6]),
		NumSamples: binary.LittleEndian.Uint16(buf[6:8]),
		StemCount:  buf[8],
		InitialState: AdpcmState{
			Predictor: int16(binary.LittleEndian.Uint16(buf[10:12])),
			StepIndex: step,
		},
	}, TadpOK
}

// EncodeTadpBlock writes a whole TADP block for pcm[:count] into out and returns its length.
func EncodeTadpBlock(pcm []int16, count int, stemCount uint8, s AdpcmState, out []byte) (int, TadpError) {
	if count > len(pcm) || count > 65535 {
		return 0, TadpTruncatedPayload
	}
	packed := PackedNibbleBytes(count)
	if len(out) < TadpHeaderBytes+packed {
		return 0, TadpOutputTooSmall
	}
	EncodeTadpHeader(TadpHeader{TadpSampleRate, uint16(count), stemCount, s}, out)
	for i := 0; i < packed; i++ {
		out[TadpHeaderBytes+i] = 0
	}
	for i := 0; i < count; i++ {
		var n uint8
		n, s = EncodeAdpcmNibble(pcm[i], s)
		at := TadpHeaderBytes + i/2
		if i%2 == 0 {
			out[at] = n & 0x0F
		} else {
			out[at] |= (n & 0x0F) << 4
		}
	}
	return TadpHeaderBytes + packed, TadpOK
}

// DecodeTadpBlock decodes a whole TADP block into pcm and returns the carry state.
func DecodeTadpBlock(buf []byte, pcm []int16) (AdpcmState, TadpError) {
	h, err := DecodeTadpHeader(buf)
	if err != TadpOK {
		return AdpcmState{}, err
	}
	count := int(h.NumSamples)
	if len(buf) < TadpHeaderBytes+PackedNibbleBytes(count) {
		return AdpcmState{}, TadpTruncatedPayload
	}
	if len(pcm) < count {
		return AdpcmState{}, TadpOutputTooSmall
	}
	s := h.InitialState
	for i := 0; i < count; i++ {
		b := buf[TadpHeaderBytes+i/2]
		n := b & 0x0F
		if i%2 == 1 {
			n = b >> 4
		}
		pcm[i], s = DecodeAdpcmNibble(n, s)
	}
	return s, TadpOK
}

// DecodeTadpLegacyGoLayout reads num_samples the way the older JS client did:
// a u32 at [6:10] masked to 24 bits. It exists only to document the byte-8 overlap.
func DecodeTadpLegacyGoLayout(buf []byte) uint32 {
	return binary.LittleEndian.Uint32(buf[6:10]) & 0x00FFFFFF
}
