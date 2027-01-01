package gpkg

import (
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/MaweuPaul/vertexsync/geom"
)

func TestWriteRoundTrip(t *testing.T) {
	want, err := Read("../testdata/parcel.gpkg")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "out.gpkg")
	if err := Write(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip mismatch\n got %+v\nwant %+v", got, want)
	}
}

func TestWriteHeaderAndRequiredSRS(t *testing.T) {
	layer, err := Read("../testdata/parcel.gpkg")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "out.gpkg")
	if err := Write(path, layer); err != nil {
		t.Fatal(err)
	}

	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	for pragma, want := range map[string]int64{"application_id": 1196444487, "user_version": 10400} {
		var got int64
		if err := db.QueryRow("PRAGMA " + pragma).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s = %d, want %d", pragma, got, want)
		}
	}
	for _, id := range []int32{4326, -1, 0, 21037} {
		var n int
		if err := db.QueryRow("SELECT count(*) FROM gpkg_spatial_ref_sys WHERE srs_id = ?", id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Errorf("srs_id %d: %d rows, want 1", id, n)
		}
	}
	var check string
	if err := db.QueryRow("PRAGMA integrity_check").Scan(&check); err != nil || check != "ok" {
		t.Errorf("integrity_check = %q, %v", check, err)
	}
	rows, err := db.Query("PRAGMA foreign_key_check")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if rows.Next() {
		t.Error("foreign_key_check reported violations")
	}
}

func TestWriteExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "exists.gpkg")
	if err := os.WriteFile(path, []byte("keep me"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Write(path, Layer{}); err == nil {
		t.Fatal("Write over an existing file: want error, got nil")
	}
	if b, _ := os.ReadFile(path); string(b) != "keep me" {
		t.Error("Write modified an existing file")
	}
}

func TestWriteWrongGeometryType(t *testing.T) {
	layer := Layer{
		Name: "p", GeomColumn: "geom", GeomType: "POLYGON",
		SRS:      SRS{ID: 21037, Name: "x", Organization: "EPSG", OrgID: 21037, Definition: "x"},
		Features: []Feature{{FID: 1, Geom: geom.Point{X: 1, Y: 2}}},
	}
	path := filepath.Join(t.TempDir(), "bad.gpkg")
	if err := Write(path, layer); err == nil {
		t.Fatal("want error for a point in a POLYGON layer")
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("failed Write left a file behind")
	}
}
