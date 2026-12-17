package geom

import (
	"bytes"
	"fmt"
	"math"
	"testing"
)

// Expected bytes generated with Python: struct.pack('>d', value).
var coordCases = []struct {
	name  string
	value float64
	want  []byte
}{
	{"zero", 0, []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}},
	{"negative zero", math.Copysign(0, -1), []byte{0x80, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}},
	{"one", 1, []byte{0x3f, 0xf0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}},
	{"minus one", -1, []byte{0xbf, 0xf0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}},
	{"half", 0.5, []byte{0x3f, 0xe0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}},
	{"positive", 123.456, []byte{0x40, 0x5e, 0xdd, 0x2f, 0x1a, 0x9f, 0xbe, 0x77}},
	{"negative", -987.654, []byte{0xc0, 0x8e, 0xdd, 0x3b, 0x64, 0x5a, 0x1c, 0xac}},
	{"large", 1e10, []byte{0x42, 0x02, 0xa0, 0x5f, 0x20, 0x00, 0x00, 0x00}},
	{"small", 1e-10, []byte{0x3d, 0xdb, 0x7c, 0xdf, 0xd9, 0xd7, 0xbd, 0xbb}},
	{"utm easting", 321456.789, []byte{0x41, 0x13, 0x9e, 0xc3, 0x27, 0xef, 0x9d, 0xb2}},
}

func TestEncodeCoord(t *testing.T) {
	for _, tc := range coordCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := EncodeCoord(tc.value); !bytes.Equal(got, tc.want) {
				t.Errorf("EncodeCoord(%g) = % x, want % x", tc.value, got, tc.want)
			}
		})
	}
}

func TestDecodeCoord(t *testing.T) {
	for _, tc := range coordCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DecodeCoord(tc.want)
			if err != nil {
				t.Fatal(err)
			}
			if math.Float64bits(got) != math.Float64bits(tc.value) {
				t.Errorf("DecodeCoord(% x) = %g, want %g", tc.want, got, tc.value)
			}
		})
	}
}

func TestDecodeCoordShortInput(t *testing.T) {
	for n := 0; n < 8; n++ {
		t.Run(fmt.Sprintf("%d bytes", n), func(t *testing.T) {
			if _, err := DecodeCoord(make([]byte, n)); err == nil {
				t.Errorf("DecodeCoord(%d bytes) returned no error", n)
			}
		})
	}
}

func TestEncodeCoords(t *testing.T) {
	want := []byte{
		0x3f, 0xf0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x3f, 0xe0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	}
	if got := EncodeCoords(Point{X: 1, Y: 0.5}); !bytes.Equal(got, want) {
		t.Errorf("EncodeCoords = % x, want % x", got, want)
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
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DecodeCoord(EncodeCoord(tc.value))
			if err != nil {
				t.Fatal(err)
			}
			if math.Float64bits(got) != math.Float64bits(tc.value) {
				t.Errorf("EncodeCoord→DecodeCoord(%g) = %g, want %g", tc.value, got, tc.value)
			}
		})
	}
}
