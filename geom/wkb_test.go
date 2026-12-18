package geom

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"reflect"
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

// Hex generated with Shapely 2.1.2 (GEOS): shapely.wkb.dumps(geom, hex=True, byte_order=...).
func TestDecodeWKBPoint(t *testing.T) {
	tests := []struct {
		name string
		hex  string
		want Point
	}{
		{"little", "0101000000B29DEF27C39E1341EC51B8E687D66241", Point{X: 321456.789, Y: 9876543.21}},
		{"big", "000000000141139EC327EF9DB24162D687E6B851EC", Point{X: 321456.789, Y: 9876543.21}},
		{"small values", "0101000000000000000000F03F000000000000E03F", Point{X: 1, Y: 0.5}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, err := DecodeWKB(mustHex(t, tc.hex))
			if err != nil {
				t.Fatal(err)
			}
			p, ok := g.(Point)
			if !ok {
				t.Fatalf("got %T, want Point", g)
			}
			if p != tc.want {
				t.Errorf("DecodeWKB = %+v, want %+v", p, tc.want)
			}
		})
	}
}

func TestDecodeWKBTypes(t *testing.T) {
	tests := []struct {
		name string
		hex  string
		want Geometry
	}{
		{"linestring", "01020000000300000000000000000000000000000000000000000000000000F03F000000000000E03FB29DEF27C39E1341EC51B8E687D66241",
			LineString{Points: []Point{{0, 0}, {1, 0.5}, {321456.789, 9876543.21}}}},
		{"polygon with hole", "0000000003000000020000000500000000000000000000000000000000402400000000000000000000000000004024000000000000402400000000000000000000000000004024000000000000000000000000000000000000000000000000000440000000000000004000000000000000401000000000000040000000000000004010000000000000401000000000000040000000000000004000000000000000",
			Polygon{Rings: []LineString{
				{Points: []Point{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}}},
				{Points: []Point{{2, 2}, {4, 2}, {4, 4}, {2, 2}}},
			}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DecodeWKB(mustHex(t, tc.hex))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("DecodeWKB = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestEncodeWKB(t *testing.T) {
	tests := []struct {
		name string
		g    Geometry
		hex  string
	}{
		{"point", Point{X: 321456.789, Y: 9876543.21},
			"0101000000B29DEF27C39E1341EC51B8E687D66241"},
		{"linestring", LineString{Points: []Point{{0, 0}, {1, 0.5}, {321456.789, 9876543.21}}},
			"01020000000300000000000000000000000000000000000000000000000000F03F000000000000E03FB29DEF27C39E1341EC51B8E687D66241"},
		{"empty linestring", LineString{}, "010200000000000000"},
		{"polygon with hole", Polygon{Rings: []LineString{
			{Points: []Point{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}}},
			{Points: []Point{{2, 2}, {4, 2}, {4, 4}, {2, 2}}},
		}}, "0103000000020000000500000000000000000000000000000000000000000000000000244000000000000000000000000000002440000000000000244000000000000000000000000000002440000000000000000000000000000000000400000000000000000000400000000000000040000000000000104000000000000000400000000000001040000000000000104000000000000000400000000000000040"},
		{"empty polygon", Polygon{}, "010300000000000000"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			want := mustHex(t, tc.hex)
			got := EncodeWKB(tc.g)
			if !bytes.Equal(got, want) {
				t.Errorf("EncodeWKB =\n% x\nwant\n% x", got, want)
			}
			back, err := DecodeWKB(got)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(EncodeWKB(back), want) {
				t.Error("decode then encode changed the bytes")
			}
		})
	}
}

func TestDecodeWKBErrors(t *testing.T) {
	tests := []struct {
		name string
		hex  string
	}{
		{"empty", ""},
		{"bad byte order", "0201000000000000000000F03F000000000000E03F"},
		{"type missing", "0101"},
		{"multipoint not supported", "010400000000000000"},
		{"linestring trailing byte", "01020000000000000000"},
		{"point z not supported", "01E9030000000000000000F03F000000000000F03F0000000000000040"},
		{"y truncated", "0101000000000000000000F03F000000000000E0"},
		{"trailing byte", "0101000000000000000000F03F000000000000E03F00"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := DecodeWKB(mustHex(t, tc.hex)); err == nil {
				t.Error("no error")
			}
		})
	}
}

// The reader starts at offset 5, past the byte-order byte and the type,
// because readLineString reads only the body of the geometry.
func TestReadLineString(t *testing.T) {
	three := []Point{{0, 0}, {1, 0.5}, {321456.789, 9876543.21}}
	tests := []struct {
		name  string
		order binary.ByteOrder
		hex   string
		want  []Point
	}{
		{"little", binary.LittleEndian,
			"01020000000300000000000000000000000000000000000000000000000000F03F000000000000E03FB29DEF27C39E1341EC51B8E687D66241",
			three},
		{"big", binary.BigEndian,
			"000000000200000003000000000000000000000000000000003FF00000000000003FE000000000000041139EC327EF9DB24162D687E6B851EC",
			three},
		{"empty", binary.LittleEndian, "010200000000000000", []Point{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data := mustHex(t, tc.hex)
			r := &reader{data: data, off: 5, order: tc.order}
			got := r.readLineString()
			if r.err != nil {
				t.Fatal(r.err)
			}
			if len(got.Points) != len(tc.want) {
				t.Fatalf("got %d points, want %d", len(got.Points), len(tc.want))
			}
			for i := range tc.want {
				if got.Points[i] != tc.want[i] {
					t.Errorf("point %d = %+v, want %+v", i, got.Points[i], tc.want[i])
				}
			}
			if r.off != len(data) {
				t.Errorf("offset = %d, want %d", r.off, len(data))
			}
		})
	}
}

func TestReadLineStringErrors(t *testing.T) {
	tests := []struct {
		name string
		hex  string
	}{
		{"count missing", "0102000000"},
		{"one point short", "01020000000300000000000000000000000000000000000000000000000000F03F000000000000E03F"},
		{"huge count", "0102000000FFFFFFFF0000000000000000"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := &reader{data: mustHex(t, tc.hex), off: 5, order: binary.LittleEndian}
			r.readLineString()
			if r.err == nil {
				t.Error("no error")
			}
		})
	}
}

func TestReadPolygon(t *testing.T) {
	triangle := [][]Point{{{0, 0}, {10, 0}, {10, 10}, {0, 0}}}
	withHole := [][]Point{
		{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}},
		{{2, 2}, {4, 2}, {4, 4}, {2, 2}},
	}
	tests := []struct {
		name  string
		order binary.ByteOrder
		hex   string
		want  [][]Point
	}{
		{"triangle", binary.LittleEndian,
			"0103000000010000000400000000000000000000000000000000000000000000000000244000000000000000000000000000002440000000000000244000000000000000000000000000000000",
			triangle},
		{"hole little", binary.LittleEndian,
			"0103000000020000000500000000000000000000000000000000000000000000000000244000000000000000000000000000002440000000000000244000000000000000000000000000002440000000000000000000000000000000000400000000000000000000400000000000000040000000000000104000000000000000400000000000001040000000000000104000000000000000400000000000000040",
			withHole},
		{"hole big", binary.BigEndian,
			"0000000003000000020000000500000000000000000000000000000000402400000000000000000000000000004024000000000000402400000000000000000000000000004024000000000000000000000000000000000000000000000000000440000000000000004000000000000000401000000000000040000000000000004010000000000000401000000000000040000000000000004000000000000000",
			withHole},
		{"empty", binary.LittleEndian, "010300000000000000", [][]Point{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data := mustHex(t, tc.hex)
			r := &reader{data: data, off: 5, order: tc.order}
			got := r.readPolygon()
			if r.err != nil {
				t.Fatal(r.err)
			}
			if len(got.Rings) != len(tc.want) {
				t.Fatalf("got %d rings, want %d", len(got.Rings), len(tc.want))
			}
			for i, ring := range tc.want {
				if len(got.Rings[i].Points) != len(ring) {
					t.Fatalf("ring %d has %d points, want %d", i, len(got.Rings[i].Points), len(ring))
				}
				for j, p := range ring {
					if got.Rings[i].Points[j] != p {
						t.Errorf("ring %d point %d = %+v, want %+v", i, j, got.Rings[i].Points[j], p)
					}
				}
			}
			if r.off != len(data) {
				t.Errorf("offset = %d, want %d", r.off, len(data))
			}
		})
	}
}

func TestReadPolygonErrors(t *testing.T) {
	tests := []struct {
		name string
		hex  string
	}{
		{"count missing", "0103000000"},
		{"second ring missing", "010300000002000000040000000000000000000000000000000000000000000000000024400000000000000000000000000000244000000000000024400000000000000000000000000000000000"},
		{"huge count", "0103000000FFFFFFFF00000000"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := &reader{data: mustHex(t, tc.hex), off: 5, order: binary.LittleEndian}
			r.readPolygon()
			if r.err == nil {
				t.Error("no error")
			}
		})
	}
}

func TestReaderShortInput(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		read func(r *reader)
	}{
		{"byte from empty", nil, func(r *reader) { r.byte() }},
		{"uint32 from 3 bytes", []byte{1, 2, 3}, func(r *reader) { r.uint32() }},
		{"float64 from 7 bytes", []byte{1, 2, 3, 4, 5, 6, 7}, func(r *reader) { r.float64() }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := &reader{data: tc.data, order: binary.LittleEndian}
			tc.read(r)
			if r.err == nil {
				t.Error("no error for short input")
			}
		})
	}
}

func TestReaderErrorIsSticky(t *testing.T) {
	r := &reader{data: []byte{1, 2, 3, 4, 5}, order: binary.LittleEndian}
	r.float64()
	first := r.err
	if got := r.byte(); got != 0 {
		t.Errorf("byte after error = %d, want 0", got)
	}
	if r.err != first {
		t.Errorf("error changed after a later read: %v", r.err)
	}
	if r.off != 0 {
		t.Errorf("offset moved to %d after a failed read, want 0", r.off)
	}
}

func TestReaderSequence(t *testing.T) {
	tests := []struct {
		name  string
		order binary.ByteOrder
		data  []byte
	}{
		{"little", binary.LittleEndian, []byte{
			0x01,
			0x01, 0x00, 0x00, 0x00,
			0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0xe0, 0x3f,
		}},
		{"big", binary.BigEndian, []byte{
			0x01,
			0x00, 0x00, 0x00, 0x01,
			0x3f, 0xe0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := &reader{data: tc.data, order: tc.order}
			b, n, f := r.byte(), r.uint32(), r.float64()
			if r.err != nil {
				t.Fatal(r.err)
			}
			if b != 1 || n != 1 || f != 0.5 {
				t.Errorf("got (%d, %d, %g), want (1, 1, 0.5)", b, n, f)
			}
			if r.off != len(tc.data) {
				t.Errorf("offset = %d, want %d", r.off, len(tc.data))
			}
		})
	}
}
