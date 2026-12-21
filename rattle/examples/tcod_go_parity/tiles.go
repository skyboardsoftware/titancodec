package parity

// Lesson 4: tiles, half-pel sampling and +128 residuals.

const (
	TcodFrameW     = 640
	TcodFrameH     = 352
	TcodTileSize   = 32
	TcodGridCols   = 20
	TcodGridRows   = 11
	TcodTotalTiles = 220
)

// TileRecord is one 4-byte tile record.
type TileRecord struct {
	TileIdx uint8
	MvXHalf int8
	MvYHalf int8
	Mode    uint8
}

// ClampU8 clamps to 0..255.
func ClampU8(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

// Interp2HalfPel is (a + b + 1) / 2.
func Interp2HalfPel(a, b uint8) uint8 { return uint8((uint16(a) + uint16(b) + 1) >> 1) }

// Interp4HalfPel is (a + b + c + d + 2) / 4.
func Interp4HalfPel(a, b, c, d uint8) uint8 {
	return uint8((uint16(a) + uint16(b) + uint16(c) + uint16(d) + 2) >> 2)
}

// EncodeResidualPixel is clamp(curr - ref + 128).
func EncodeResidualPixel(curr, ref uint8) uint8 { return ClampU8(int(curr) - int(ref) + 128) }

// DecodeResidualPixel is clamp(ref + patch - 128).
func DecodeResidualPixel(ref, patch uint8) uint8 { return ClampU8(int(ref) + int(patch) - 128) }

// EncodeTileRecord writes rec at out[off:off+4].
func EncodeTileRecord(rec TileRecord, out []byte, off int) bool {
	if off < 0 || off+4 > len(out) || rec.TileIdx >= TcodTotalTiles {
		return false
	}
	out[off] = rec.TileIdx
	out[off+1] = uint8(rec.MvXHalf)
	out[off+2] = uint8(rec.MvYHalf)
	out[off+3] = rec.Mode
	return true
}

// DecodeTileRecord reads a record at buf[off:off+4].
func DecodeTileRecord(buf []byte, off int) (TileRecord, bool) {
	if off < 0 || off > len(buf) || len(buf)-off < 4 {
		return TileRecord{}, false
	}
	if buf[off] >= TcodTotalTiles {
		return TileRecord{}, false
	}
	return TileRecord{buf[off], int8(buf[off+1]), int8(buf[off+2]), buf[off+3]}, true
}

// TileOrigin returns the top-left pixel of tile idx.
func TileOrigin(idx uint8) (int, int) {
	return int(idx%TcodGridCols) * TcodTileSize, int(idx/TcodGridCols) * TcodTileSize
}

// IsQuadrantActive mirrors the Rattle function of the same name.
func IsQuadrantActive(mode, px, py uint8) bool {
	if mode&0x03 != 3 {
		return true
	}
	mask := (mode >> 4) & 0x0F
	if mask == 0 {
		return true
	}
	q := (py>>4)*2 + (px >> 4)
	return mask&(1<<q) != 0
}
