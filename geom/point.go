package geom

import (
	"encoding/binary"
	"errors"
	"math"
)

type Point struct {
	X float64
	Y float64
}

type LineString struct {
	Points []Point
}

type Polygon struct {
	Rings []LineString
}

// EncodeCoords encodes X and Y as big-endian float64 values.
func EncodeCoords(p Point) []byte {
	byte1, byte2 := EncodeCoord(p.X), EncodeCoord(p.Y)

	return append(byte1, byte2...)
}

func EncodeCoord(value float64) []byte {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, math.Float64bits(value))
	return buf
}

func DecodeCoord(data []byte) (float64, error) {
	if len(data) < 8 {
		return 0, errors.New("DecodeCoord: need 8 bytes")
	}
	return math.Float64frombits(binary.BigEndian.Uint64(data)), nil
}
