package gpkg

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/MaweuPaul/vertexsync/geom"
)

func TestReadParcel(t *testing.T) {
	layer, err := Read("../testdata/parcel.gpkg")
	if err != nil {
		t.Fatal(err)
	}
	if layer.Name != "parcel" {
		t.Errorf("Name = %q, want %q", layer.Name, "parcel")
	}
	if layer.GeomColumn != "geom" || layer.GeomType != "POLYGON" {
		t.Errorf("geometry column = %q %q, want \"geom\" \"POLYGON\"", layer.GeomColumn, layer.GeomType)
	}
	srs := layer.SRS
	if srs.ID != 21037 || srs.Organization != "EPSG" || srs.OrgID != 21037 || srs.Name != "Arc 1960 / UTM zone 37S" {
		t.Errorf("SRS = %d %q %q %d", srs.ID, srs.Name, srs.Organization, srs.OrgID)
	}

	wantCols := []Column{{Name: "parcel_no", Type: "TEXT"}}
	if !reflect.DeepEqual(layer.Columns, wantCols) {
		t.Errorf("Columns = %v, want %v", layer.Columns, wantCols)
	}

	if len(layer.Features) != 1 {
		t.Fatalf("len(Features) = %d, want 1", len(layer.Features))
	}
	f := layer.Features[0]
	if got := f.Attrs["parcel_no"]; got != "NAIROBI/BLOCK1/101" {
		t.Errorf("parcel_no = %v (%T), want %q", got, got, "NAIROBI/BLOCK1/101")
	}
	pg, ok := f.Geom.(geom.Polygon)
	if !ok {
		t.Fatalf("Geom is %T, want geom.Polygon", f.Geom)
	}
	if len(pg.Rings) != 1 || len(pg.Rings[0].Points) != 6 {
		t.Errorf("polygon shape: %d rings, want 1 ring of 6 points", len(pg.Rings))
	}
}

func TestReadMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.gpkg")
	_, err := Read(path)
	if err == nil {
		t.Fatal("Read of a missing file: want error, got nil")
	}
	t.Log(err)
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Read created %s; it must not create files", path)
	}
}
