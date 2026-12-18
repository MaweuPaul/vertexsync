package geom

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"testing"
)

var orders = []struct {
	name  string
	order binary.ByteOrder
}{
	{"big", binary.BigEndian},
	{"little", binary.LittleEndian},
}

// Expected bytes generated with Python: struct.pack('>d', value) and struct.pack('<d', value).
var coordCases = []struct {
	name   string
	value  float64
	big    []byte
	little []byte
}{
	{"zero", 0,
		[]byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		[]byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}},
	{"negative zero", math.Copysign(0, -1),
		[]byte{0x80, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		[]byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x80}},
	{"one", 1,
		[]byte{0x3f, 0xf0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		[]byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0xf0, 0x3f}},
	{"minus one", -1,
		[]byte{0xbf, 0xf0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		[]byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0xf0, 0xbf}},
	{"half", 0.5,
		[]byte{0x3f, 0xe0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		[]byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0xe0, 0x3f}},
	{"positive", 123.456,
		[]byte{0x40, 0x5e, 0xdd, 0x2f, 0x1a, 0x9f, 0xbe, 0x77},
		[]byte{0x77, 0xbe, 0x9f, 0x1a, 0x2f, 0xdd, 0x5e, 0x40}},
	{"negative", -987.654,
		[]byte{0xc0, 0x8e, 0xdd, 0x3b, 0x64, 0x5a, 0x1c, 0xac},
		[]byte{0xac, 0x1c, 0x5a, 0x64, 0x3b, 0xdd, 0x8e, 0xc0}},
	{"large", 1e10,
		[]byte{0x42, 0x02, 0xa0, 0x5f, 0x20, 0x00, 0x00, 0x00},
		[]byte{0x00, 0x00, 0x00, 0x20, 0x5f, 0xa0, 0x02, 0x42}},
	{"small", 1e-10,
		[]byte{0x3d, 0xdb, 0x7c, 0xdf, 0xd9, 0xd7, 0xbd, 0xbb},
		[]byte{0xbb, 0xbd, 0xd7, 0xd9, 0xdf, 0x7c, 0xdb, 0x3d}},
	{"utm easting", 321456.789,
		[]byte{0x41, 0x13, 0x9e, 0xc3, 0x27, 0xef, 0x9d, 0xb2},
		[]byte{0xb2, 0x9d, 0xef, 0x27, 0xc3, 0x9e, 0x13, 0x41}},
}

func wantBytes(big, little []byte, order binary.ByteOrder) []byte {
	if order == binary.LittleEndian {
		return little
	}
	return big
}

func TestEncodeCoord(t *testing.T) {
	for _, o := range orders {
		for _, tc := range coordCases {
			t.Run(o.name+"/"+tc.name, func(t *testing.T) {
				want := wantBytes(tc.big, tc.little, o.order)
				if got := EncodeCoord(tc.value, o.order); !bytes.Equal(got, want) {
					t.Errorf("EncodeCoord(%g) = % x, want % x", tc.value, got, want)
				}
			})
		}
	}
}

func TestDecodeCoord(t *testing.T) {
	for _, o := range orders {
		for _, tc := range coordCases {
			t.Run(o.name+"/"+tc.name, func(t *testing.T) {
				data := wantBytes(tc.big, tc.little, o.order)
				got, err := DecodeCoord(data, o.order)
				if err != nil {
					t.Fatal(err)
				}
				if math.Float64bits(got) != math.Float64bits(tc.value) {
					t.Errorf("DecodeCoord(% x) = %g, want %g", data, got, tc.value)
				}
			})
		}
	}
}

func TestDecodeCoordShortInput(t *testing.T) {
	for _, o := range orders {
		for n := 0; n < 8; n++ {
			t.Run(fmt.Sprintf("%s/%d bytes", o.name, n), func(t *testing.T) {
				if _, err := DecodeCoord(make([]byte, n), o.order); err == nil {
					t.Errorf("DecodeCoord(%d bytes) returned no error", n)
				}
			})
		}
	}
}

func TestEncodeCoords(t *testing.T) {
	tests := []struct {
		name  string
		order binary.ByteOrder
		want  []byte
	}{
		{"big", binary.BigEndian, []byte{
			0x3f, 0xf0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
			0x3f, 0xe0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		}},
		{"little", binary.LittleEndian, []byte{
			0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0xf0, 0x3f,
			0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0xe0, 0x3f,
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := EncodeCoords(Point{X: 1, Y: 0.5}, tc.order); !bytes.Equal(got, tc.want) {
				t.Errorf("EncodeCoords = % x, want % x", got, tc.want)
			}
		})
	}
}

func TestEncodeDecodeCoord(t *testing.T) {
	testCases := []struct {
		name  string
		value float64
	}{
		{"zero", 0.0},
		{"positive", 123.456},
		{"negative", -987.654},
		{"large", 1e10},
		{"small", 1e-10},
	}
	for _, o := range orders {
		for _, tc := range testCases {
			t.Run(o.name+"/"+tc.name, func(t *testing.T) {
				got, err := DecodeCoord(EncodeCoord(tc.value, o.order), o.order)
				if err != nil {
					t.Fatal(err)
				}
				if math.Float64bits(got) != math.Float64bits(tc.value) {
					t.Errorf("EncodeCoord→DecodeCoord(%g) = %g, want %g", tc.value, got, tc.value)
				}
			})
		}
	}
}
