package gpkg

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/MaweuPaul/vertexsync/geom"
)

// Table DDL as in the OGC GeoPackage 1.4 spec (Annex C), matching what GDAL writes.
const (
	createSpatialRefSys = `CREATE TABLE gpkg_spatial_ref_sys (srs_name TEXT NOT NULL,srs_id INTEGER NOT NULL PRIMARY KEY,organization TEXT NOT NULL,organization_coordsys_id INTEGER NOT NULL,definition TEXT NOT NULL,description TEXT)`
	createContents      = `CREATE TABLE gpkg_contents (table_name TEXT NOT NULL PRIMARY KEY,data_type TEXT NOT NULL,identifier TEXT UNIQUE,description TEXT DEFAULT '',last_change DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),min_x DOUBLE, min_y DOUBLE,max_x DOUBLE, max_y DOUBLE,srs_id INTEGER,CONSTRAINT fk_gc_r_srs_id FOREIGN KEY (srs_id) REFERENCES gpkg_spatial_ref_sys(srs_id))`
	createGeomColumns   = `CREATE TABLE gpkg_geometry_columns (table_name TEXT NOT NULL,column_name TEXT NOT NULL,geometry_type_name TEXT NOT NULL,srs_id INTEGER NOT NULL,z TINYINT NOT NULL,m TINYINT NOT NULL,CONSTRAINT pk_geom_cols PRIMARY KEY (table_name, column_name),CONSTRAINT uk_gc_table_name UNIQUE (table_name),CONSTRAINT fk_gc_tn FOREIGN KEY (table_name) REFERENCES gpkg_contents(table_name),CONSTRAINT fk_gc_srs FOREIGN KEY (srs_id) REFERENCES gpkg_spatial_ref_sys (srs_id))`

	applicationID = 0x47504B47 // "GPKG"
	userVersion   = 10400      // GeoPackage 1.4.0
)

// requiredSRS are the rows every GeoPackage must contain (spec Requirement 11).
var requiredSRS = []SRS{
	{ID: 4326, Name: "WGS 84 geodetic", Organization: "EPSG", OrgID: 4326,
		Definition: `GEOGCS["WGS 84",DATUM["WGS_1984",SPHEROID["WGS 84",6378137,298.257223563,AUTHORITY["EPSG","7030"]],AUTHORITY["EPSG","6326"]],PRIMEM["Greenwich",0,AUTHORITY["EPSG","8901"]],UNIT["degree",0.0174532925199433,AUTHORITY["EPSG","9122"]],AXIS["Latitude",NORTH],AXIS["Longitude",EAST],AUTHORITY["EPSG","4326"]]`},
	{ID: -1, Name: "Undefined Cartesian SRS", Organization: "NONE", OrgID: -1, Definition: "undefined"},
	{ID: 0, Name: "Undefined geographic SRS", Organization: "NONE", OrgID: 0, Definition: "undefined"},
}

// Write writes layer as a new GeoPackage at path. It fails if path already exists.
func Write(path string, layer Layer) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("gpkg: %s already exists", path)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("gpkg: %w", err)
	}
	if err := write(path, layer); err != nil {
		os.Remove(path)
		return err
	}
	return nil
}

func write(path string, layer Layer) error {
	if layer.Name == "" || layer.GeomColumn == "" || layer.GeomType == "" {
		return errors.New("gpkg: layer needs Name, GeomColumn and GeomType")
	}

	db, err := sql.Open("sqlite", "file:"+path+"?mode=rwc")
	if err != nil {
		return err
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("gpkg: create %s: %w", path, err)
	}
	defer tx.Rollback()

	stmts := []string{
		fmt.Sprintf("PRAGMA application_id = %d", applicationID),
		fmt.Sprintf("PRAGMA user_version = %d", userVersion),
		createSpatialRefSys,
		createContents,
		createGeomColumns,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("gpkg: %w", err)
		}
	}

	insertSRS := "INSERT OR IGNORE INTO gpkg_spatial_ref_sys (srs_name, srs_id, organization, organization_coordsys_id, definition) VALUES (?, ?, ?, ?, ?)"
	for _, s := range append([]SRS{layer.SRS}, requiredSRS...) {
		if _, err := tx.Exec(insertSRS, s.Name, s.ID, s.Organization, s.OrgID, s.Definition); err != nil {
			return fmt.Errorf("gpkg: insert srs %d: %w", s.ID, err)
		}
	}

	if _, err := tx.Exec("INSERT INTO gpkg_contents (table_name, data_type, identifier, srs_id) VALUES (?, 'features', ?, ?)",
		layer.Name, layer.Name, layer.SRS.ID); err != nil {
		return fmt.Errorf("gpkg: insert gpkg_contents: %w", err)
	}
	if _, err := tx.Exec("INSERT INTO gpkg_geometry_columns (table_name, column_name, geometry_type_name, srs_id, z, m) VALUES (?, ?, ?, ?, 0, 0)",
		layer.Name, layer.GeomColumn, layer.GeomType, layer.SRS.ID); err != nil {
		return fmt.Errorf("gpkg: insert gpkg_geometry_columns: %w", err)
	}

	defs := []string{
		`"fid" INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL`,
		quoteIdent(layer.GeomColumn) + " " + layer.GeomType,
	}
	names := []string{`"fid"`, quoteIdent(layer.GeomColumn)}
	for _, c := range layer.Columns {
		defs = append(defs, quoteIdent(c.Name)+" "+c.Type)
		names = append(names, quoteIdent(c.Name))
	}
	if _, err := tx.Exec("CREATE TABLE " + quoteIdent(layer.Name) + " (" + strings.Join(defs, ", ") + ")"); err != nil {
		return fmt.Errorf("gpkg: create table %s: %w", layer.Name, err)
	}

	placeholders := strings.TrimSuffix(strings.Repeat("?, ", len(names)), ", ")
	ins, err := tx.Prepare("INSERT INTO " + quoteIdent(layer.Name) + " (" + strings.Join(names, ", ") + ") VALUES (" + placeholders + ")")
	if err != nil {
		return fmt.Errorf("gpkg: %w", err)
	}
	defer ins.Close()

	for _, f := range layer.Features {
		var blob []byte
		if f.Geom != nil {
			if t := typeName(f.Geom); layer.GeomType != "GEOMETRY" && t != layer.GeomType {
				return fmt.Errorf("gpkg: fid %d: %s in a %s layer", f.FID, t, layer.GeomType)
			}
			blob = geom.EncodeGPKG(f.Geom, layer.SRS.ID)
		}
		args := []any{f.FID, blob}
		for _, c := range layer.Columns {
			args = append(args, f.Attrs[c.Name])
		}
		if _, err := ins.Exec(args...); err != nil {
			return fmt.Errorf("gpkg: insert fid %d: %w", f.FID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("gpkg: commit: %w", err)
	}
	return nil
}

func typeName(g geom.Geometry) string {
	switch g.(type) {
	case geom.Point:
		return "POINT"
	case geom.LineString:
		return "LINESTRING"
	case geom.Polygon:
		return "POLYGON"
	}
	return ""
}
