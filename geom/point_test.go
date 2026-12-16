package geom

import (
	"math"
	"testing"
)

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
