package geom

import (
	"encoding/binary"
	"errors"
	"math"
)

// Geometry is a Point, LineString or Polygon.
type Geometry interface {
	isGeometry()
}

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

func (Point) isGeometry()      {}
func (LineString) isGeometry() {}
func (Polygon) isGeometry()    {}

// EncodeCoords encodes X then Y as float64 values in the given byte order.
func EncodeCoords(p Point, order binary.ByteOrder) []byte {
	x, y := EncodeCoord(p.X, order), EncodeCoord(p.Y, order)
	return append(x, y...)
}

// EncodeCoord encodes value as 8 bytes in the given byte order.
func EncodeCoord(value float64, order binary.ByteOrder) []byte {
	buf := make([]byte, 8)
	order.PutUint64(buf, math.Float64bits(value))
	return buf
}

// DecodeCoord decodes the first 8 bytes of data as a float64 in the given byte order.
func DecodeCoord(data []byte, order binary.ByteOrder) (float64, error) {
	if len(data) < 8 {
		return 0, errors.New("DecodeCoord: need 8 bytes")
	}
	return math.Float64frombits(order.Uint64(data)), nil
}
