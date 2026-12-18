package geom

import (
	"encoding/binary"
	"fmt"
	"math"
)

var envelopeSizes = [8]int{0, 32, 48, 48, 64, -1, -1, -1}

// DecodeGPKG decodes a GeoPackage geometry blob and returns its geometry and SRS ID.
func DecodeGPKG(blob []byte) (Geometry, int32, error) {
	r := &reader{data: blob}

	magic := r.next(2)
	version := r.byte()
	flags := r.byte()
	if r.err != nil {
		return nil, 0, r.err
	}
	if string(magic) != "GP" {
		return nil, 0, fmt.Errorf("geom: not a GeoPackage geometry, magic %q", magic)
	}
	if version != 0 {
		return nil, 0, fmt.Errorf("geom: unsupported GeoPackage geometry version %d", version)
	}
	if flags&0x20 != 0 {
		return nil, 0, fmt.Errorf("geom: extended GeoPackage geometries are not supported")
	}

	r.order = binary.BigEndian
	if flags&1 == 1 {
		r.order = binary.LittleEndian
	}

	srsID := int32(r.uint32())
	size := envelopeSizes[(flags>>1)&7]
	if size < 0 {
		return nil, 0, fmt.Errorf("geom: invalid GeoPackage envelope type %d", (flags>>1)&7)
	}
	r.next(size)
	if r.err != nil {
		return nil, 0, r.err
	}

	g, err := DecodeWKB(blob[r.off:])
	if err != nil {
		return nil, 0, err
	}
	return g, srsID, nil
}

// EncodeGPKG encodes g as a little-endian GeoPackage geometry blob, laid out as GDAL writes it.
func EncodeGPKG(g Geometry, srsID int32) []byte {
	b := []byte{'G', 'P', 0, 0}
	b = binary.LittleEndian.AppendUint32(b, uint32(srsID))

	minX, maxX, minY, maxY, ok := bounds(g)
	_, isPoint := g.(Point)
	switch {
	case !ok:
		b[3] = 0x11
	case isPoint:
		b[3] = 0x01
	default:
		b[3] = 0x03
		for _, v := range []float64{minX, maxX, minY, maxY} {
			b = binary.LittleEndian.AppendUint64(b, math.Float64bits(v))
		}
	}
	return append(b, EncodeWKB(g)...)
}

func bounds(g Geometry) (minX, maxX, minY, maxY float64, ok bool) {
	minX, minY = math.Inf(1), math.Inf(1)
	maxX, maxY = math.Inf(-1), math.Inf(-1)
	add := func(p Point) {
		minX, maxX = math.Min(minX, p.X), math.Max(maxX, p.X)
		minY, maxY = math.Min(minY, p.Y), math.Max(maxY, p.Y)
		ok = true
	}
	switch g := g.(type) {
	case Point:
		add(g)
	case LineString:
		for _, p := range g.Points {
			add(p)
		}
	case Polygon:
		for _, ring := range g.Rings {
			for _, p := range ring.Points {
				add(p)
			}
		}
	}
	return minX, maxX, minY, maxY, ok
}
