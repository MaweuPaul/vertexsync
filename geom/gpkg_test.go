package geom

import (
	"reflect"
	"strings"
	"testing"
)

// The geom column of testdata/parcel.gpkg, written by GDAL 3.12.4.
const parcelBlob = "475000032D5200008B6CE7FB8E5F0F41A8C64B37DB600F413D0AD783FFCC62418D976EDE05CD624101030000000100000006000000295C8FC2A25F0F413D0AD783FFCC62417B14AE47C7600F41CDCCCC1800CD6241A8C64B37DB600F4160E5D0AA04CD62415EBA490C30600F418D976EDE05CD62418B6CE7FB8E5F0F414E6210E003CD6241295C8FC2A25F0F413D0AD783FFCC6241"

func TestDecodeGPKGParcel(t *testing.T) {
	g, srsID, err := DecodeGPKG(mustHex(t, parcelBlob))
	if err != nil {
		t.Fatal(err)
	}
	if srsID != 21037 {
		t.Errorf("srs_id = %d, want 21037", srsID)
	}
	want := Polygon{Rings: []LineString{{Points: []Point{
		{257012.345, 9857020.120},
		{257048.910, 9857024.775},
		{257051.402, 9857061.338},
		{257030.006, 9857070.951},
		{257009.873, 9857055.002},
		{257012.345, 9857020.120},
	}}}}
	if !reflect.DeepEqual(g, want) {
		t.Errorf("DecodeGPKG = %+v, want %+v", g, want)
	}
}

func TestDecodeGPKGEnvelopeTypes(t *testing.T) {
	point := "0101000000000000000000F03F000000000000E03F"
	tests := []struct {
		name   string
		header string
	}{
		{"no envelope", "47500001E6100000"},
		{"xy", "47500003E6100000" + zeros(32)},
		{"xyz", "47500005E6100000" + zeros(48)},
		{"xym", "47500007E6100000" + zeros(48)},
		{"xyzm", "47500009E6100000" + zeros(64)},
		{"big-endian header", "47500000000010E6"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, srsID, err := DecodeGPKG(mustHex(t, tc.header+point))
			if err != nil {
				t.Fatal(err)
			}
			if srsID != 4326 {
				t.Errorf("srs_id = %d, want 4326", srsID)
			}
			if g != (Point{X: 1, Y: 0.5}) {
				t.Errorf("geometry = %+v, want {1 0.5}", g)
			}
		})
	}
}

func TestDecodeGPKGErrors(t *testing.T) {
	point := "0101000000000000000000F03F000000000000E03F"
	tests := []struct {
		name string
		hex  string
	}{
		{"empty", ""},
		{"bad magic", "47510001E6100000" + point},
		{"version 1", "47500101E6100000" + point},
		{"extended", "47500021E6100000" + point},
		{"envelope type 5", "4750000BE6100000" + point},
		{"envelope truncated", "47500003E6100000" + zeros(16)},
		{"bad wkb", "47500001E6100000" + "0101"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := DecodeGPKG(mustHex(t, tc.hex)); err == nil {
				t.Error("no error")
			}
		})
	}
}

func zeros(n int) string {
	return strings.Repeat("00", n)
}
