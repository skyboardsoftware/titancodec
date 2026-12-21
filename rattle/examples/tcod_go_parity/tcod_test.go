package parity

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"hash/crc32"
	"math/rand"
	"testing"
)

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Lesson 1

var goldenL1 = TcodHeader{Version: 0x31, FPS: 24, SegIdx: 7, TotalSegs: 120, Flags: 0x1CFF, AdpcmLen: 8012}

func TestLesson01GoldenVector(t *testing.T) {
	var wire [16]byte
	if !EncodeTCODHeader(goldenL1, wire[:]) {
		t.Fatal("encode failed")
	}
	want := mustHex(t, "54434f44311807007800ff1c4c1f0000")
	if !bytes.Equal(wire[:], want) {
		t.Fatalf("L1 wire mismatch:\n got % X\nwant % X", wire[:], want)
	}
	got, err := DecodeTCODHeader(wire[:])
	if err != TcodOK || got != goldenL1 {
		t.Fatalf("L1 decode: %+v err=%d", got, err)
	}
	lod := LodTier(got.Flags)
	if lod != 1 || TileSizeForLod(lod) != 16 {
		t.Fatalf("L1 LOD: lod=%d tile=%d", lod, TileSizeForLod(lod))
	}
}

func TestLesson01RejectsBadInput(t *testing.T) {
	var wire [16]byte
	EncodeTCODHeader(goldenL1, wire[:])
	for n := 0; n < 16; n++ {
		if _, err := DecodeTCODHeader(wire[:n]); err != TcodTruncatedHeader {
			t.Fatalf("prefix %d: err=%d", n, err)
		}
	}
	bad := wire
	bad[1] = 'X'
	if _, err := DecodeTCODHeader(bad[:]); err != TcodBadMagic {
		t.Fatalf("magic: err=%d", err)
	}
	bad = wire
	bad[4] = 0x30
	if _, err := DecodeTCODHeader(bad[:]); err != TcodUnsupportedVersion {
		t.Fatalf("version: err=%d", err)
	}
	bad = wire
	bad[5] = 0
	if _, err := DecodeTCODHeader(bad[:]); err != TcodZeroFPS {
		t.Fatalf("fps: err=%d", err)
	}
	var small [15]byte
	if EncodeTCODHeader(goldenL1, small[:]) {
		t.Fatal("encode into 15 bytes should fail")
	}
}

func TestLesson01RoundTripAllLods(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	var wire [16]byte
	for i := 0; i < 20000; i++ {
		h := TcodHeader{0x31, uint8(1 + rng.Intn(255)), uint16(rng.Intn(65536)), uint16(rng.Intn(65536)), uint16(rng.Intn(65536)), rng.Uint32()}
		EncodeTCODHeader(h, wire[:])
		got, err := DecodeTCODHeader(wire[:])
		if err != TcodOK || got != h {
			t.Fatalf("round trip %+v -> %+v err=%d", h, got, err)
		}
		lod := LodTier(h.Flags)
		if lod != uint8((h.Flags/4096)%4) || 640>>lod != 20*(32>>lod) || 352>>lod != 11*(32>>lod) {
			t.Fatalf("LOD geometry flags=%#x lod=%d", h.Flags, lod)
		}
	}
	for lod, want := range []uint8{32, 16, 8, 4} {
		if TileSizeForLod(uint8(lod)) != want {
			t.Fatalf("tile size lod %d", lod)
		}
	}
}

// Lesson 2

var goldenL2 = Tm32Header{
	TotalSegs: 2, TotalFrames: 48, HeaderSize: 64, ContainerFlags: 0x000D,
	Width: 640, Height: 352, FPS: 24, CodecVersion: 0x31, CodecFlags: 0x0CFF,
	AudioSampleRate: 16000, AudioChannels: 1, AudioBits: 4,
	DurationMs: 2000, PosterTimeMs: 3000,
	PosterOffset: 64, PosterLen: 128, IcoOffset: 192, IcoLen: 0,
	SegTableOffset: 192, DataStartOffset: 208,
}

func TestLesson02GoldenCRC(t *testing.T) {
	if crc32.ChecksumIEEE([]byte("123456789")) != 0xCBF43926 {
		t.Fatal("CRC32 check value")
	}
	var hdr [64]byte
	crc, ok := EncodeTM32Header(goldenL2, hdr[:])
	if !ok || crc != 0x69FCB375 {
		t.Fatalf("L2 CRC got 0x%08X, want 0x69FCB375", crc)
	}
	got, err := DecodeTM32Header(hdr[:], 208)
	if err != Tm32OK {
		t.Fatalf("L2 decode err=%d", err)
	}
	want := goldenL2
	want.HeaderCRC32 = 0x69FCB375
	if got != want {
		t.Fatalf("L2 decode %+v", got)
	}
	if _, err := DecodeTM32Header(hdr[:], 207); err != Tm32InvalidLayoutBounds {
		t.Fatalf("L2 short file accepted: err=%d", err)
	}
}

func TestLesson02RejectsHostileLayouts(t *testing.T) {
	var hdr [64]byte
	EncodeTM32Header(goldenL2, hdr[:])
	restamp := func(h *[64]byte) { binary.LittleEndian.PutUint32(h[60:64], crc32.ChecksumIEEE(h[0:60])) }

	// poster_offset 0xFFFFFFF0 + poster_len 0x100 wraps in 32-bit arithmetic.
	wrap := hdr
	binary.LittleEndian.PutUint32(wrap[36:40], 0xFFFFFFF0)
	binary.LittleEndian.PutUint32(wrap[40:44], 0x100)
	restamp(&wrap)
	if _, err := DecodeTM32Header(wrap[:], 1<<20); err != Tm32InvalidLayoutBounds {
		t.Fatalf("wrapping poster accepted: err=%d", err)
	}

	inside := hdr
	binary.LittleEndian.PutUint32(inside[36:40], 63)
	restamp(&inside)
	if _, err := DecodeTM32Header(inside[:], 208); err != Tm32InvalidLayoutBounds {
		t.Fatalf("poster inside header accepted: err=%d", err)
	}

	corrupt := hdr
	corrupt[20] ^= 0x01
	if _, err := DecodeTM32Header(corrupt[:], 208); err != Tm32BadCrc32 {
		t.Fatalf("corrupt header accepted: err=%d", err)
	}

	magic := hdr
	magic[3] = '3'
	if _, err := DecodeTM32Header(magic[:], 208); err != Tm32BadMagic {
		t.Fatalf("magic: err=%d", err)
	}

	size := hdr
	binary.LittleEndian.PutUint16(size[12:14], 60)
	if _, err := DecodeTM32Header(size[:], 208); err != Tm32BadHeaderSize {
		t.Fatalf("size: err=%d", err)
	}
	for n := 0; n < 64; n++ {
		if _, err := DecodeTM32Header(hdr[:n], 208); err != Tm32TruncatedContainer {
			t.Fatalf("prefix %d: err=%d", n, err)
		}
	}
}

func TestLesson02SeekTable(t *testing.T) {
	file := make([]byte, 208+64)
	h := goldenL2
	EncodeTM32Header(h, file[:64])
	binary.LittleEndian.PutUint32(file[192:196], 208)
	binary.LittleEndian.PutUint32(file[196:200], 30)
	binary.LittleEndian.PutUint32(file[200:204], 242)
	binary.LittleEndian.PutUint32(file[204:208], 25)
	e0, err0 := ReadSeekEntryO1(file, h, 0)
	e1, err1 := ReadSeekEntryO1(file, h, 1)
	if err0 != Tm32OK || err1 != Tm32OK || e0 != (SeekEntry{208, 30}) || e1 != (SeekEntry{242, 25}) {
		t.Fatalf("seek entries %+v %+v err=%d %d", e0, e1, err0, err1)
	}
	if _, err := ReadSeekEntryO1(file, h, 2); err != Tm32SegmentOutOfRange {
		t.Fatalf("out of range: err=%d", err)
	}
	if _, err := ReadSeekEntryO1(file[:199], h, 0); err != Tm32TruncatedContainer {
		t.Fatalf("truncated table: err=%d", err)
	}
	// seg_table_offset 0xFFFFFFF8 + 3 * 8 wraps in 32-bit arithmetic.
	huge := h
	huge.SegTableOffset = 0xFFFFFFF8
	huge.TotalSegs = 8
	if _, err := ReadSeekEntryO1(file, huge, 3); err != Tm32TruncatedContainer {
		t.Fatalf("huge offset accepted: err=%d", err)
	}
}

// Lesson 3

func TestLesson03GoldenVector(t *testing.T) {
	s := AdpcmState{Predictor: 1000, StepIndex: 10}
	var nibbles [4]uint8
	for i, sample := range []int16{1000, 1250, 900, 1400} {
		nibbles[i], s = EncodeAdpcmNibble(sample, s)
	}
	packed := [2]byte{nibbles[0] | nibbles[1]<<4, nibbles[2] | nibbles[3]<<4}
	if packed != [2]byte{0x70, 0x7F} || s != (AdpcmState{1115, 33}) {
		t.Fatalf("L3 encode packed=%X state=%+v", packed, s)
	}
	d := AdpcmState{Predictor: 1000, StepIndex: 10}
	var decoded [4]int16
	for i, n := range nibbles {
		decoded[i], d = DecodeAdpcmNibble(n, d)
	}
	if decoded != [4]int16{1002, 1033, 965, 1115} || d != s {
		t.Fatalf("L3 decode %v state=%+v", decoded, d)
	}
}

func TestLesson03BlockRoundTripAndCarry(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	pcm := make([]int16, 16000)
	v := 0
	for i := range pcm {
		v += rng.Intn(4001) - 2000
		if v > 32767 {
			v = 32767
		} else if v < -32768 {
			v = -32768
		}
		pcm[i] = int16(v)
	}
	block := make([]byte, 8012)
	start := AdpcmState{Predictor: 0, StepIndex: 0}
	n, err := EncodeTadpBlock(pcm, len(pcm), 1, start, block)
	if err != TadpOK || n != 8012 {
		t.Fatalf("encode n=%d err=%d", n, err)
	}
	h, herr := DecodeTadpHeader(block)
	if herr != TadpOK || h.NumSamples != 16000 || h.StemCount != 1 || h.SampleRate != 16000 {
		t.Fatalf("header %+v err=%d", h, herr)
	}
	out := make([]int16, 16000)
	carry, derr := DecodeTadpBlock(block, out)
	if derr != TadpOK || carry.StepIndex > 88 {
		t.Fatalf("decode err=%d carry=%+v", derr, carry)
	}
	// Encoder and decoder must agree on every reconstructed sample: re-encode from decoded.
	s := start
	for i := 0; i < len(pcm); i++ {
		nib, next := EncodeAdpcmNibble(pcm[i], s)
		rec, _ := DecodeAdpcmNibble(nib, s)
		if rec != out[i] || next.StepIndex > 88 {
			t.Fatalf("sample %d: encoder %d decoder %d", i, rec, out[i])
		}
		s = next
	}
	if s != carry {
		t.Fatalf("carry mismatch %+v %+v", s, carry)
	}
	// Odd sample count pads the last high nibble with zero.
	n, err = EncodeTadpBlock(pcm, 3, 2, start, block)
	if err != TadpOK || n != 14 {
		t.Fatalf("odd count n=%d err=%d", n, err)
	}
}

func TestLesson03HeaderRejectsAndLegacyOverlap(t *testing.T) {
	var hdr [12]byte
	EncodeTadpHeader(TadpHeader{16000, 16000, 1, AdpcmState{1000, 10}}, hdr[:])
	want := mustHex(t, "54414450803e803e018ae803")
	if !bytes.Equal(hdr[:], want) {
		t.Fatalf("TADP header % X want % X", hdr[:], want)
	}
	bad := hdr
	bad[9] = 0x80 | 89
	if _, err := DecodeTadpHeader(bad[:]); err != TadpBadStepIndex {
		t.Fatalf("step 89 accepted: err=%d", err)
	}
	bad = hdr
	bad[8] = 5
	if _, err := DecodeTadpHeader(bad[:]); err != TadpBadStemCount {
		t.Fatalf("stem 5 accepted: err=%d", err)
	}

	// The older Go writer: PutUint32 at [6:10], then out[8] = stem_count.
	var legacy [12]byte
	copy(legacy[0:4], "TADP")
	binary.LittleEndian.PutUint32(legacy[6:10], 16000)
	legacy[8] = 1
	if got := DecodeTadpLegacyGoLayout(legacy[:]); got != 81536 {
		t.Fatalf("legacy read %d, expected the documented 81536", got)
	}
	if binary.LittleEndian.Uint16(hdr[6:8]) != 16000 {
		t.Fatal("clean layout lost num_samples")
	}
}

// Lesson 4

func TestLesson04HalfPelExhaustive(t *testing.T) {
	for a := 0; a < 256; a++ {
		for b := 0; b < 256; b++ {
			if got := Interp2HalfPel(uint8(a), uint8(b)); int(got) != (a+b+1)/2 || got < uint8(min(a, b)) {
				t.Fatalf("interp2(%d,%d)=%d", a, b, got)
			}
		}
	}
	if Interp2HalfPel(255, 255) != 255 || Interp4HalfPel(255, 255, 255, 255) != 255 {
		t.Fatal("half-pel overflow")
	}
	rng := rand.New(rand.NewSource(4))
	for i := 0; i < 200000; i++ {
		a, b, c, d := rng.Intn(256), rng.Intn(256), rng.Intn(256), rng.Intn(256)
		if int(Interp4HalfPel(uint8(a), uint8(b), uint8(c), uint8(d))) != (a+b+c+d+2)/4 {
			t.Fatal("interp4")
		}
	}
}

func TestLesson04ResidualRoundTripExhaustive(t *testing.T) {
	for curr := 0; curr < 256; curr++ {
		for ref := 0; ref < 256; ref++ {
			patch := EncodeResidualPixel(uint8(curr), uint8(ref))
			got := DecodeResidualPixel(uint8(ref), patch)
			delta := curr - ref
			if delta >= -128 && delta <= 127 {
				if int(got) != curr {
					t.Fatalf("residual curr=%d ref=%d got=%d", curr, ref, got)
				}
			} else {
				// Outside -128..127 the stored residual saturates, so decoding gives the nearest
				// representable pixel: ref + 127 above, ref - 128 below.
				want := ref + 127
				if delta < -128 {
					want = ref - 128
				}
				if int(got) != want {
					t.Fatalf("residual clamp curr=%d ref=%d got=%d want=%d", curr, ref, got, want)
				}
			}
			if curr == ref && patch != 128 {
				t.Fatalf("zero residual is %d", patch)
			}
		}
	}
}

func TestLesson04TileRecordsAndGeometry(t *testing.T) {
	var buf [8]byte
	for idx := 0; idx < 256; idx++ {
		rec := TileRecord{uint8(idx), -32, 31, 0xF3}
		ok := EncodeTileRecord(rec, buf[:], 2)
		if ok != (idx < 220) {
			t.Fatalf("encode idx %d ok=%v", idx, ok)
		}
		buf[2] = uint8(idx)
		buf[3], buf[4], buf[5] = 0xE0, 31, 0xF3
		got, dok := DecodeTileRecord(buf[:], 2)
		if dok != (idx < 220) {
			t.Fatalf("decode idx %d ok=%v", idx, dok)
		}
		if dok && (got != (TileRecord{uint8(idx), -32, 31, 0xF3})) {
			t.Fatalf("record %+v", got)
		}
		if idx < 220 {
			x, y := TileOrigin(uint8(idx))
			if x+32 > 640 || y+32 > 352 {
				t.Fatalf("tile %d origin %d,%d", idx, x, y)
			}
		}
	}
	if _, ok := DecodeTileRecord(buf[:], 5); ok {
		t.Fatal("short record accepted")
	}
	// Split4x16 with only the bottom-right quadrant active.
	mode := uint8(3 | 0x8<<4)
	if IsQuadrantActive(mode, 0, 0) || IsQuadrantActive(mode, 31, 0) || IsQuadrantActive(mode, 0, 31) || !IsQuadrantActive(mode, 31, 31) {
		t.Fatal("quadrant mask")
	}
	if !IsQuadrantActive(1, 0, 0) || !IsQuadrantActive(3, 0, 0) {
		t.Fatal("non-split or empty mask should be active")
	}
}

// Lesson 5

func TestLesson05HashesAndFrames(t *testing.T) {
	stem := []byte("reel_01_intro")
	h8, id16 := ComputeReelHash8(stem), ComputeReelID16(stem)
	if h8 != 0x33 || id16 != 0x284F {
		t.Fatalf("hashes h8=0x%02X id16=0x%04X", h8, id16)
	}
	if ComputeReelHash8(nil) != 1 {
		t.Fatal("empty stem hash should fall back to 1")
	}
	rng := rand.New(rand.NewSource(5))
	for i := 0; i < 20000; i++ {
		s := make([]byte, rng.Intn(40))
		rng.Read(s)
		if ComputeReelHash8(s) == 0 {
			t.Fatal("hash8 is zero")
		}
		if id := ComputeReelID16(s); id == 0 || id == 0xFFFF {
			t.Fatalf("id16 is 0x%04X", id)
		}
	}
	if ScaleMvForLod(-32, 0) != -32 || ScaleMvForLod(-32, 3) != -4 || ScaleMvForLod(31, 2) != 7 {
		t.Fatal("LOD motion vector scaling")
	}

	req := LodPhaserRequest{LodTier: 2, SegIdx: 0x1234, ReelHash: h8, Flags: 0x05, ReelID: id16}
	var ad [8]byte
	EncodeLodPhaser(req, ad[:])
	if want := mustHex(t, "ad02341233054f28"); !bytes.Equal(ad[:], bytes.ReplaceAll(want, []byte(" "), nil)) {
		t.Fatalf("0xAD wire % X", ad[:])
	}
	if got, ok := DecodeLodPhaser(ad[:]); !ok || got != req {
		t.Fatalf("0xAD decode %+v", got)
	}
	if _, ok := DecodeLodPhaser(ad[:7]); ok {
		t.Fatal("short 0xAD accepted")
	}

	payload := []byte("TCOD_TEST_PAYLOAD")
	frame := make([]byte, 6+10+len(payload))
	WriteTmb1Header(1, frame)
	end := AppendTmb1Entry(Tmb1EntryHeader{id16, h8, 1, 3, uint32(len(payload))}, payload, frame, 6)
	if end != len(frame) || string(frame[0:4]) != "TMB1" || binary.LittleEndian.Uint16(frame[6:8]) != 0x284F {
		t.Fatalf("TMB1 frame % X end=%d", frame, end)
	}
	if AppendTmb1Entry(Tmb1EntryHeader{PayloadLen: 3}, payload, frame, 6) != -1 {
		t.Fatal("payload_len mismatch accepted")
	}

	var ac [20]byte
	WriteOpAcHeader(1, 24, h8, 7, 120, 0x0102030405060708, ac[:])
	want := mustHex(t, "ac46183307000000780000000807060504030201")
	if !bytes.Equal(ac[:], want) {
		t.Fatalf("0xAC wire % X want % X", ac[:], want)
	}
}

// Zero-allocation hot paths.

func BenchmarkTCODHeaderEncodeDecode(b *testing.B) {
	var wire [16]byte
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		h := goldenL1
		h.SegIdx = uint16(i)
		EncodeTCODHeader(h, wire[:])
		DecodeTCODHeader(wire[:])
	}
}

func BenchmarkTM32HeaderCRC(b *testing.B) {
	var hdr [64]byte
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		EncodeTM32Header(goldenL2, hdr[:])
		DecodeTM32Header(hdr[:], 208)
	}
}

func BenchmarkADPCMEncodeSecond(b *testing.B) {
	var pcm [16000]int16
	for i := range pcm {
		pcm[i] = int16((i*37)%20000 - 10000)
	}
	var block [8012]byte
	b.ReportAllocs()
	b.SetBytes(32000)
	for i := 0; i < b.N; i++ {
		EncodeTadpBlock(pcm[:], len(pcm), 1, AdpcmState{}, block[:])
	}
}

func BenchmarkReelHashes(b *testing.B) {
	stem := []byte("reel_01_intro")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		ComputeReelHash8(stem)
		ComputeReelID16(stem)
	}
}
