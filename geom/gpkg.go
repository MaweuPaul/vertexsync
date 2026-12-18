package geom

import (
	"encoding/binary"
	"fmt"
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
