package gpkg

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/MaweuPaul/vertexsync/geom"
	_ "modernc.org/sqlite"
)

// Layer is one feature table of a GeoPackage.
type Layer struct {
	Name     string
	SrsID    int32
	Columns  []Column
	Features []Feature
}

// Column is an attribute column, excluding the primary key and geometry.
type Column struct {
	Name string
	Type string
}

// Feature is one row of a layer. Geom is nil when the geometry is NULL.
type Feature struct {
	FID   int64
	Geom  geom.Geometry
	Attrs map[string]any
}

func Read(path string) (Layer, error) {
	var name string
	var srsID int32
	var geomCol string

	// Read-only, so a mistyped path fails instead of SQLite creating an empty database there.
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		return Layer{}, err
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		return Layer{}, fmt.Errorf("gpkg: open %s: %w", path, err)
	}

	err = db.QueryRow("SELECT table_name, column_name, srs_id FROM gpkg_geometry_columns").Scan(&name, &geomCol, &srsID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Layer{}, fmt.Errorf("no geometry columns found in %s: %w", path, err)
		}
		return Layer{}, fmt.Errorf("querying gpkg_geometry_columns failed: %w", err)
	}

	rows, err := db.Query("PRAGMA table_info(" + quoteIdent(name) + ")")
	if err != nil {
		return Layer{}, fmt.Errorf("gpkg: table_info %s: %w", name, err)
	}
	defer rows.Close()

	var fidCol string
	var cols []Column
	for rows.Next() {
		var (
			cid, notnull, pk int
			colName, colType string
			dflt             any
		)
		if err := rows.Scan(&cid, &colName, &colType, &notnull, &dflt, &pk); err != nil {
			return Layer{}, fmt.Errorf("gpkg: table_info %s: %w", name, err)
		}
		switch {
		case pk == 1:
			fidCol = colName
		case colName == geomCol:
		default:
			cols = append(cols, Column{Name: colName, Type: colType})
		}
	}
	if err := rows.Err(); err != nil {
		return Layer{}, fmt.Errorf("gpkg: table_info %s: %w", name, err)
	}
	if fidCol == "" {
		return Layer{}, fmt.Errorf("gpkg: table %s has no primary key", name)
	}

	selected := []string{quoteIdent(fidCol), quoteIdent(geomCol)}
	for _, c := range cols {
		selected = append(selected, quoteIdent(c.Name))
	}
	frows, err := db.Query("SELECT " + strings.Join(selected, ", ") + " FROM " + quoteIdent(name))
	if err != nil {
		return Layer{}, fmt.Errorf("gpkg: select %s: %w", name, err)
	}
	defer frows.Close()

	var features []Feature
	for frows.Next() {
		var f Feature
		var blob []byte
		dest := []any{&f.FID, &blob}
		for range cols {
			dest = append(dest, new(any))
		}
		if err := frows.Scan(dest...); err != nil {
			return Layer{}, fmt.Errorf("gpkg: select %s: %w", name, err)
		}

		if blob != nil {
			g, blobSrs, err := geom.DecodeGPKG(blob)
			if err != nil {
				return Layer{}, fmt.Errorf("gpkg: fid %d: %w", f.FID, err)
			}
			if blobSrs != srsID {
				return Layer{}, fmt.Errorf("gpkg: fid %d: srs_id %d, layer has %d", f.FID, blobSrs, srsID)
			}
			f.Geom = g
		}

		f.Attrs = make(map[string]any, len(cols))
		for i, c := range cols {
			f.Attrs[c.Name] = *dest[i+2].(*any)
		}
		features = append(features, f)
	}
	if err := frows.Err(); err != nil {
		return Layer{}, fmt.Errorf("gpkg: select %s: %w", name, err)
	}

	return Layer{
		Name:     name,
		SrsID:    srsID,
		Columns:  cols,
		Features: features,
	}, nil
}

func quoteIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}
