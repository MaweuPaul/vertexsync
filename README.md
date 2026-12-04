# vertexsync

Geometry-aware version control for survey data.

When two surveyors edit the same parcel offline and then sync, tools such as Mergin Maps' Geodiff and Kart compare whole features or rows. Any edit to the same parcel becomes a conflict, and one version is set aside. vertexsync compares **individual vertices** instead. It merges edits that don't overlap, and it uses survey accuracy to decide when two vertices are the same point.

> **Status:** early development. The package layout exists; the implementation is in progress.

## How it works

```
  base.gpkg ─┐
  ours.gpkg ─┼─► [ Go engine ] ─► merged.gpkg + conflicts.json
theirs.gpkg ─┘        ▲
                      │ runs the CLI
             [ QGIS plugin (Python) ]  shows conflicts on the map

             [ Evaluation (Python) ]   compares vertexsync, Geodiff and Kart
                                       on the same test edits
```

## Layout

| Path | Purpose |
|---|---|
| `geom` | Point, LineString and Polygon types; WKB encoding |
| `gpkg` | GeoPackage reading and writing (pure Go, no cgo) |
| `diff` | Feature matching by ID, then vertex matching within a tolerance |
| `merge` | Three-way merge per attribute and per vertex, with typed conflicts |
| `topology` | Keeps shared parcel boundaries consistent |
| `validate` | Checks merged polygons: closed rings, no self-intersections |
| `cmd/gvc` | Command-line tool |
| `plugin` | QGIS plugin (Python) |
| `eval` | Evaluation against Geodiff and Kart (Python) |
| `testdata` | GeoPackage fixtures |
| `docs` | Design notes and the conflict format |

## Planned usage

```sh
gvc diff a.gpkg b.gpkg
gvc merge base.gpkg ours.gpkg theirs.gpkg -o merged.gpkg
```

## Building

Requires Go 1.27 or later.

```sh
go build ./...
go test ./...
```

## License

MIT. See [LICENSE](LICENSE).
