<div align="center">

<img src="assets/logo.svg" width="120" alt="vertexsync logo">

# vertexsync

**Geometry-aware version control for survey data.**

vertexsync merges edits to GeoPackage layers one vertex at a time, not one feature at a time. When two surveyors edit the same parcel offline, it keeps both sets of changes when they don't overlap. It also uses the positional accuracy of each survey to tell a real edit apart from measurement noise.

[![ci](https://github.com/MaweuPaul/vertexsync/actions/workflows/ci.yml/badge.svg)](https://github.com/MaweuPaul/vertexsync/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**Status: early development.** The architecture and package layout are in place. The implementation is in progress; see [Roadmap](#roadmap).

</div>

---

## The problem

Field data collection is increasingly offline-first. Surveyors take copies of a GeoPackage to site, edit them on tablets or GNSS controllers with no connection, and sync when they get back. When two people have edited the same layer, their changes have to be merged.

Existing GIS version-control tools, such as Mergin Maps' Geodiff and Kart, compare data **at the level of a feature, or row**. That works for attribute tables, but it is too coarse for geometry:

- If two people edit the **same parcel**, the tools report a conflict, even when one moved the north-east corner and the other added a vertex on the southern boundary.
- One version goes into a conflict file, and someone has to find and re-apply the lost edit by hand, often days later and away from the field.
- A corner re-observed 2 cm away from its old position counts as a change, even when the instrument is only good to ±3 cm. Measurement noise turns into conflicts.

### Example

A parcel has five corners in the base version. Two surveyors work offline:

| | Edit | Feature-level merge | vertexsync |
|---|---|---|---|
| Surveyor A | Re-observes corner 2, which moves 0.8 m | Conflict: the parcel was edited twice | Corner 2 is updated |
| Surveyor B | Adds a vertex between corners 4 and 5 where a fence was found | One edit goes to a conflict file | The new vertex is inserted |
| Both | Re-observe corner 3, 2 cm apart, at ±3 cm accuracy | Counted as a change and a conflict | Same point within accuracy, so no conflict |

The result is one merged parcel with both surveyors' work and no conflict for anyone to resolve.

## Approach

vertexsync performs a **three-way merge** (base, ours, theirs), as Git does for text, but its unit of comparison is the vertex, not the line or the row.

1. **Match features** between versions by a stable identifier.
2. **Match vertices** within each feature, treating two vertices as the same point if they lie within a tolerance. The tolerance can come from the **positional accuracy recorded with the survey**, not from one fixed global value.
3. **Merge** attribute by attribute and vertex by vertex. Changes that don't overlap are combined automatically. Overlapping changes become **typed conflicts**, such as both sides moving the same vertex to different places, or one side deleting a vertex the other moved.
4. **Preserve topology**, so that parcels sharing a boundary stay consistent after the merge.
5. **Validate** the merged geometry: rings are closed and polygons don't intersect themselves.

The output is a merged GeoPackage and a machine-readable `conflicts.json`. A QGIS plugin will display the conflicts on the map for resolution.

## Architecture

```
  base.gpkg ─┐
  ours.gpkg ─┼─► [ Go engine ] ─► merged.gpkg + conflicts.json
theirs.gpkg ─┘        ▲
                      │ runs the CLI
             [ QGIS plugin (Python) ]  shows conflicts on the map

             [ Evaluation (Python) ]   compares vertexsync, Geodiff and Kart
                                       on the same test edits
```

The core engine is written in Go with no cgo; the SQLite driver is pure Go. It builds into a single static binary for Windows, Linux and macOS.

| Package | Responsibility |
|---|---|
| [`geom`](geom) | Point, LineString and Polygon types; WKB encoding and decoding |
| [`gpkg`](gpkg) | GeoPackage reading and writing |
| [`diff`](diff) | Feature matching by ID, then vertex matching within a tolerance |
| [`merge`](merge) | Three-way merge per attribute and per vertex, with typed conflicts |
| [`topology`](topology) | Keeps shared parcel boundaries consistent |
| [`validate`](validate) | Checks merged polygons for closed rings and self-intersections |
| [`cmd/gvc`](cmd/gvc) | Command-line interface |
| [`plugin`](plugin) | QGIS plugin (Python) |
| [`eval`](eval) | Evaluation against Geodiff and Kart (Python) |

Dependencies point one way (`geom` ← `diff` ← `merge` ← `cmd`). File input and output are kept in `gpkg`, so the merge logic can be tested without touching the filesystem.

## Planned usage

```sh
# Show vertex-level differences between two versions
gvc diff before.gpkg after.gpkg

# Three-way merge
gvc merge base.gpkg ours.gpkg theirs.gpkg -o merged.gpkg
```

## Roadmap

- [x] Project structure
- [ ] Geometry types and WKB, tested against real GeoPackage bytes
- [ ] GeoPackage reading and writing
- [ ] Feature-level diff
- [ ] Vertex-level diff with tolerance
- [ ] Three-way merge and conflict types
- [ ] Topology preservation and validation
- [ ] `gvc` command-line interface
- [ ] QGIS plugin
- [ ] Evaluation against Geodiff and Kart: auto-merge rate, correctness and speed
- [ ] Sync service: HTTP API with PostGIS storage for uploading versions, running merges and resolving conflicts

## Building from source

Requires Go 1.27 or later.

```sh
git clone https://github.com/MaweuPaul/vertexsync.git
cd vertexsync
go build ./...
go test ./...
```

## Related work

- [Geodiff](https://github.com/MerginMaps/geodiff): diff and rebase for GeoPackage, used by Mergin Maps
- [Kart](https://github.com/koordinates/kart): Git-based version control for geospatial and tabular data

vertexsync is not meant to replace these tools. It explores whether merging at the vertex level, with awareness of survey accuracy, can safely resolve conflicts they leave to the user.

## License

MIT. See [LICENSE](LICENSE).
