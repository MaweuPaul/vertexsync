package geom

import (
	"encoding/binary"
	"fmt"
	"math"
)

const (
	wkbPoint      = 1
	wkbLineString = 2
	wkbPolygon    = 3
)

// DecodeWKB decodes a 2D WKB Point, LineString or Polygon in either byte order.
func DecodeWKB(data []byte) (Geometry, error) {
	r := &reader{data: data}

	order := r.byte()
	if r.err != nil {
		return nil, r.err
	}
	switch order {
	case 0:
		r.order = binary.BigEndian
	case 1:
		r.order = binary.LittleEndian
	default:
		return nil, fmt.Errorf("geom: invalid WKB byte order %d", order)
	}

	typ := r.uint32()
	if r.err != nil {
		return nil, r.err
	}

	var g Geometry
	switch typ {
	case wkbPoint:
		g = r.readPoint()
	case wkbLineString:
		g = r.readLineString()
	case wkbPolygon:
		g = r.readPolygon()
	default:
		return nil, fmt.Errorf("geom: unsupported WKB geometry type %d", typ)
	}

	if r.err != nil {
		return nil, r.err
	}
	if r.off != len(data) {
		return nil, fmt.Errorf("geom: %d unexpected bytes after WKB geometry", len(data)-r.off)
	}
	return g, nil
}

// EncodeWKB encodes g as little-endian 2D WKB.
func EncodeWKB(g Geometry) []byte {
	b := []byte{1}
	switch g := g.(type) {
	case Point:
		b = binary.LittleEndian.AppendUint32(b, wkbPoint)
		b = appendPoint(b, g)
	case LineString:
		b = binary.LittleEndian.AppendUint32(b, wkbLineString)
		b = appendLineString(b, g)
	case Polygon:
		b = binary.LittleEndian.AppendUint32(b, wkbPolygon)
		b = appendPolygon(b, g)
	default:
		panic(fmt.Sprintf("geom: cannot encode %T", g))
	}
	return b
}

func appendPoint(b []byte, p Point) []byte {
	b = binary.LittleEndian.AppendUint64(b, math.Float64bits(p.X))
	return binary.LittleEndian.AppendUint64(b, math.Float64bits(p.Y))
}

func appendLineString(b []byte, ls LineString) []byte {
	b = binary.LittleEndian.AppendUint32(b, uint32(len(ls.Points)))
	for _, p := range ls.Points {
		b = appendPoint(b, p)
	}
	return b
}

func appendPolygon(b []byte, pg Polygon) []byte {
	b = binary.LittleEndian.AppendUint32(b, uint32(len(pg.Rings)))
	for _, ring := range pg.Rings {
		b = appendLineString(b, ring)
	}
	return b
}

func (r *reader) readPoint() Point {
	x := r.float64()
	y := r.float64()
	return Point{X: x, Y: y}
}

func (r *reader) readLineString() LineString {
	n := r.uint32()
	if r.err != nil {
		return LineString{}
	}
	// A corrupt count could ask for billions of points; refuse before allocating.
	if remaining := len(r.data) - r.off; uint64(n)*16 > uint64(remaining) {
		r.err = fmt.Errorf("geom: line string has %d points but only %d bytes remain", n, remaining)
		return LineString{}
	}
	points := make([]Point, n)
	for i := range points {
		points[i] = r.readPoint()
	}
	return LineString{Points: points}
}

func (r *reader) readPolygon() Polygon {
	n := r.uint32()
	if r.err != nil {
		return Polygon{}
	}
	if remaining := len(r.data) - r.off; uint64(n)*4 > uint64(remaining) {
		r.err = fmt.Errorf("geom: polygon has %d rings but only %d bytes remain", n, remaining)
		return Polygon{}
	}
	rings := make([]LineString, n)
	for i := range rings {
		rings[i] = r.readLineString()
		if r.err != nil {
			return Polygon{}
		}
	}
	return Polygon{Rings: rings}
}

type reader struct {
	data  []byte
	off   int
	order binary.ByteOrder
	err   error
}

func (r *reader) next(n int) []byte {
	if r.err != nil {
		return nil
	}
	if r.off+n > len(r.data) {
		r.err = fmt.Errorf("geom: unexpected end of data at byte %d, need %d more", r.off, n)
		return nil
	}
	b := r.data[r.off : r.off+n]
	r.off += n
	return b
}

func (r *reader) byte() byte {
	b := r.next(1)
	if b == nil {
		return 0
	}
	return b[0]
}

func (r *reader) uint32() uint32 {
	b := r.next(4)
	if b == nil {
		return 0
	}
	return r.order.Uint32(b)
}

func (r *reader) float64() float64 {
	b := r.next(8)
	if b == nil {
		return 0
	}
	return math.Float64frombits(r.order.Uint64(b))
}
