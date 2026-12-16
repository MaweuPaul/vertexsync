# vertexsync system design

Status: draft, 2026-12-16. **OPEN** marks decisions still to be made. Diagrams are Mermaid and render on GitHub; sources are also in `diagrams/`.

## 1. Goals and non-goals

**Goals**
- Three-way merge (base, ours, theirs) of GeoPackage layers at **vertex** level, not feature level.
- Treat two observations of the same point as equal when they agree within **survey accuracy**.
- Produce a valid merged GeoPackage plus a machine-readable list of typed conflicts.
- Single static Go binary (no cgo) for Windows, Linux and macOS.
- Measurably fewer false conflicts than Geodiff and Kart on the same edits (the thesis claim).

**Non-goals (for now)**
- Hosting, sync servers or user accounts in the core engine. The engine only merges what it is given; the optional sync service (section 16) is a separate layer on top.
- Full Git-like history. There is no commit graph, only base/ours/theirs.
- Raster data, curved geometries, 3D topology.
- Coordinate reprojection. All three inputs must share one CRS.

## 2. Terminology

| Term | Meaning |
|---|---|
| base | Common ancestor both surveyors copied |
| ours / theirs | The two edited copies |
| feature | One row of a layer: stable ID, geometry, attributes |
| vertex | One coordinate in a ring or line, addressed by (ring, index) |
| accuracy | Horizontal positional accuracy of a vertex, in CRS units (m) |
| tolerance | Max distance at which two vertices count as the same point |
| conflict | A change from ours and from theirs that cannot both be kept |

## 3. System context

```mermaid
flowchart LR
  B[base.gpkg] --> E
  O[ours.gpkg] --> E
  T[theirs.gpkg] --> E
  E[Go engine<br/>gvc] --> M[merged.gpkg]
  E --> C[conflicts.json]
  P[QGIS plugin<br/>Python] -- runs CLI --> E
  C --> P
  V[Evaluation<br/>Python] -- same edits --> E & G[Geodiff] & K[Kart]
```

Three consumers sit on one engine: the `gvc` CLI, the QGIS plugin (which shells out to the CLI) and the evaluation harness (which runs vertexsync, Geodiff and Kart on the same inputs).

### 3.1 Complete system

Every component, the merge pipeline inside the engine, where each conflict kind comes from, and the resolve loop.

```mermaid
flowchart LR
  subgraph IN[Inputs]
    B[(base.gpkg)]
    O[(ours.gpkg)]
    T[(theirs.gpkg)]
  end

  subgraph GVC[gvc engine - Go, single static binary]
    direction TB
    RD[gpkg: read layers<br/>GPKG blob to WKB to geom]
    SC{schema and CRS match?}
    FD[diff: join on gvc_id<br/>unchanged / modified / added / deleted]
    VD[diff: vertex edit scripts<br/>keep / move / insert / delete<br/>tol = k * sqrt of acc_a² + acc_b²]
    MG[merge: feature, attribute, vertex<br/>3-way rules]
    TP[topology: propagate shared corners]
    VL[validate: closed rings,<br/>no self-intersection, holes inside]
    WR[gpkg: copy base as template,<br/>replace rows in one transaction]
    RD --> SC
    SC -- yes --> FD --> VD --> MG --> TP --> VL --> WR
  end

  subgraph OUT[Outputs]
    M[(merged.gpkg)]
    C[/conflicts.json<br/>typed, per vertex/]
  end

  subgraph PLUG[QGIS plugin - Python]
    direction TB
    PD[pick files, run gvc merge]
    PM[show conflicts on map]
    PR[user picks ours / theirs / base]
    PD --> PM --> PR
  end

  subgraph EV[Evaluation - Python]
    direction TB
    GEN[generator: real parcels +<br/>synthetic edits + noise + truth]
    RUN[run each system]
    MET[metrics: auto-merge rate,<br/>false conflicts, wrong merges, speed]
    GEN --> RUN --> MET
  end

  GD[Geodiff]
  KT[Kart]

  B & O & T --> RD
  SC -- no --> X[schema conflict<br/>exit 2]
  WR --> M & C
  MG -. move_move, move_delete,<br/>insert_insert, attr_attr,<br/>feature_delete_edit .-> C
  TP -. topology .-> C
  VL -. invalid_result .-> C

  PD -- gvc merge --> GVC
  C --> PM
  PR -- writes resolved,<br/>runs gvc resolve --> RS[gvc resolve]
  RS --> M

  RUN --> GVC & GD & KT
```

## 4. Package architecture

```mermaid
flowchart TD
  cmd[cmd/gvc] --> gpkg & merge & topology & validate
  merge --> diff & geom
  diff --> geom
  topology --> geom
  validate --> geom
  gpkg --> geom
```

| Package | Responsibility | Depends on |
|---|---|---|
| `geom` | Point, LineString, Polygon (+ Multi*), WKB and GeoPackage geometry blob encode/decode, distance | stdlib |
| `gpkg` | Open/read/write GeoPackage (SQLite, pure Go driver), map rows to `Layer`/`Feature` | `geom` |
| `diff` | Feature matching by ID; vertex matching and edit scripts within tolerance | `geom` |
| `merge` | Three-way merge per attribute and vertex; produce merged layer + conflicts | `diff`, `geom` |
| `topology` | Keep shared boundaries consistent across features | `geom` |
| `validate` | Check output geometry: closed rings, no self-intersection | `geom` |
| `cmd/gvc` | CLI wiring, flags, exit codes, JSON output | all |
| `plugin/` | QGIS plugin (Python) | calls `gvc` |
| `eval/` | Evaluation harness (Python) | calls `gvc`, Geodiff, Kart |

Rules: dependencies point one way; only `gpkg` and `cmd/gvc` touch the filesystem; core packages take and return plain Go values so they are unit-testable without files.

## 5. Data model

```mermaid
classDiagram
  class Geometry {
    <<interface>>
  }
  class Point { X float64; Y float64 }
  class LineString { Points []Point }
  class Polygon { Rings []LineString }
  class MultiPolygon { Polygons []Polygon }
  class Feature { ID string; Geom Geometry; Attrs map; Accuracy optional }
  class Layer { Name string; SrsID int; Schema []Column; Features map~ID~Feature }
  class Conflict { ID int; Layer string; Kind string; FeatureID string; Ring int; Vertex int; Base; Ours; Theirs; Tolerance float64; Resolved }
  Geometry <|.. Point
  Geometry <|.. LineString
  Geometry <|.. Polygon
  Geometry <|.. MultiPolygon
  MultiPolygon *-- Polygon
  Polygon *-- LineString
  LineString *-- Point
  Feature --> Geometry
  Layer *-- Feature
  Conflict ..> Feature : refers to
```

- A `Layer` holds `Features` keyed by stable ID, plus its schema (column names and types) and CRS (`srs_id`).
- A `Feature` holds an ID, a geometry, an attribute map, and optional per-vertex accuracy.
- Polygon ring 0 is the exterior; later rings are holes. Rings are stored closed (first = last); the closing vertex is not merged separately.
- Vertex address: `(part, ring, index)` for multi-geometries, `(ring, index)` for polygons, `index` for lines.

### 5.1 Feature identity (OPEN, recommendation in `research.md`)
GeoPackage `fid` is renumbered by QGIS on export, split and re-add, so it is not a safe merge key. Proposal: a TEXT column `gvc_id` holding a UUID. `gvc init` adds it and fills it on base; features without it in ours/theirs are treated as new. Fallback to `fid` only with a warning.

### 5.2 Accuracy storage (OPEN)
WKB holds only x, y (z, m). Options:
1. **Per-feature column** (`gvc_acc`, metres). Simple; coarse.
2. **Side table** `gvc_vertex_accuracy(layer, gvc_id, ring, idx, acc)`. Precise; must be kept in step with edits.
3. **M value** of each vertex used as accuracy. No extra table, but misuses M and many tools drop it.

Whatever is chosen, missing accuracy falls back to a configured fixed tolerance.

## 6. GeoPackage I/O (`gpkg`)

- Reads `gpkg_contents` and `gpkg_geometry_columns` to find feature layers, geometry column and `srs_id`.
- Geometry column holds a **GeoPackage binary blob**: header (`GP` magic, version, flags with byte order and envelope type, `srs_id`, optional envelope) followed by standard **WKB**.
- WKB byte order is set per geometry by its first byte (0 = big-endian, 1 = little-endian). GDAL and QGIS write little-endian, so decoding must honour the flag; encoding writes little-endian.
- Writing: copy base file as a template (keeps metadata, styles, extensions), then replace feature rows of merged layers in one transaction.
- Refuse to run if the three inputs differ in layer schema or `srs_id` (reported as a schema conflict, not silently merged).
- SQLite driver: pure Go (`modernc.org/sqlite` is the usual choice). **OPEN:** confirm.

## 7. Diff (`diff`)

### 7.1 Feature level
For each layer, join base, ours and theirs on `gvc_id` and classify each ID per side as **unchanged, modified, added or deleted**. Attribute changes are compared per column.

### 7.2 Vertex level
For one ring in base and the same ring on one side, produce an **edit script**: keep, move, insert, delete.

1. Two vertices **match** if `dist(a, b) <= tol(a, b)` (section 8).
2. Align the two vertex sequences with an alignment step (LCS or edit-distance style) where "equal" means "match". Matched pairs within noise are **keep**.
3. Unmatched base vertices are **delete**; unmatched side vertices are **insert**, anchored to the base segment they fall in (between which two kept vertices).
4. Ring start may rotate after editing; normalise by rotating to the best-matching start before aligning.

**OPEN:** alignment algorithm details, and when a large displacement is a **move** versus delete + insert.

## 8. Tolerance rule

`tol(a, b) = k * sqrt(acc_a² + acc_b²)`, with k ≈ 1–2 (≈95% confidence for k≈2 under a normal error model).

- If either accuracy is missing, use `--tolerance` (fixed fallback).
- A change smaller than `tol` between base and a side is **noise**, not an edit.
- **OPEN:** value of k; fallback default; whether a floor (e.g. 1 mm) is needed for float noise.
- **OPEN:** what "accuracy" means. If `acc` is 1σ per axis, the distance between two observations follows a Rayleigh distribution and 95% needs k ≈ 2.45, not 2. If `acc` is already a 95% figure (as in NGS-92 or many receiver exports), k ≈ 1. Receivers also report HRMS or CEP. Fix one definition and convert on import.

The thesis experiment compares this rule to a fixed tolerance on false-conflict rate.

## 9. Merge (`merge`)

```mermaid
flowchart TD
  R[Read 3 GeoPackages<br/>gpkg] --> SC{Same schema and CRS?}
  SC -- no --> X[schema conflict, exit 2]
  SC -- yes --> F[Join features on gvc_id<br/>diff]
  F --> A[Classify per side: unchanged / modified / added / deleted]
  A --> VX[Vertex edit scripts within tolerance<br/>diff]
  VX --> MG[3-way merge per attribute and vertex<br/>merge]
  MG --> TP[Propagate shared-corner moves<br/>topology]
  TP --> VL[Check rings and self-intersection<br/>validate]
  VL --> W[Write merged.gpkg + conflicts.json<br/>gpkg]
  MG -. conflicts .-> CJ[(conflicts)]
  TP -. topology .-> CJ
  VL -. invalid_result .-> CJ
  CJ --> W
```

### 9.1 Feature level

| ours \ theirs | unchanged | modified | deleted |
|---|---|---|---|
| unchanged | keep base | take theirs | delete |
| modified | take ours | **attribute + vertex merge** | conflict `feature_delete_edit` |
| deleted | delete | conflict `feature_delete_edit` | delete |

Features added on either side have new IDs and are always kept.

### 9.2 Attribute level
Per column, like Git per line: one side changed → take it; both changed to equal values → take it; both changed differently → `attr_attr` conflict.

### 9.3 Vertex level

This diagram covers moves only; deletes and inserts follow the bullets below it.

```mermaid
flowchart TD
  S{Ours vs base?} -- same --> T1{Theirs vs base?}
  T1 -- same --> K[Keep base]
  T1 -- changed --> TH[Take theirs]
  S -- changed --> T2{Theirs vs base?}
  T2 -- same --> OU[Take ours]
  T2 -- changed --> EQ{Ours ≈ theirs<br/>within tolerance?}
  EQ -- yes --> OU2[Take either, no conflict]
  EQ -- no --> CF[Conflict]
```

Combine the two edit scripts against base:
- Edits on different base vertices or segments are applied together.
- Both moved the same vertex: same place within tolerance → take either (**OPEN:** ours, theirs, or the accuracy-weighted mean); else `move_move`.
- One moved, the other deleted → `move_delete`.
- Both inserted in the same base segment: same points within tolerance → keep once; else `insert_insert`.
- Conflicting vertices keep the **base** position in the merged output, so the geometry stays usable while the conflict is open.

## 10. Topology (`topology`)

Parcels share boundaries. If ours moves a shared corner in parcel A only, parcel B now has a gap or overlap.

- Detect shared vertices in base: vertices of different features within tolerance of each other.
- After merge, if a shared vertex moved in one feature but not the other, propagate the move to every feature that shared it.
- If propagation clashes with a conflicting edit in another feature, report a `topology` conflict.
- **OPEN:** scope for v1 (shared vertices only, or also vertex-on-segment).

## 11. Validation (`validate`)

Runs on every merged geometry. Failures do not stop the merge; they become `invalid_result` conflicts.
- Rings closed, with at least 4 positions (3 distinct).
- No self-intersection (segment intersection test; sweep-line if performance needs it).
- Holes inside the exterior; no duplicate consecutive vertices.
- **OPEN:** enforce ring orientation (GeoPackage does not require it).

## 12. Conflicts

| Kind | Meaning |
|---|---|
| `move_move` | Both moved the same vertex to different places |
| `move_delete` | One moved a vertex the other deleted |
| `insert_insert` | Both inserted different vertices in the same segment |
| `attr_attr` | Both changed one attribute to different values |
| `feature_delete_edit` | One deleted a feature the other edited |
| `topology` | Shared-boundary propagation clashes with an edit |
| `invalid_result` | Merge applied cleanly but validation failed |
| `schema` | Layers differ in columns or CRS |

### 12.1 `conflicts.json` (OPEN, draft)

```json
{
  "version": 1,
  "inputs": {"base": "base.gpkg", "ours": "ours.gpkg", "theirs": "theirs.gpkg"},
  "summary": {"features": 120, "auto_merged": 37, "conflicts": 2},
  "conflicts": [
    {"id": 1, "layer": "parcels", "kind": "move_move", "feature_id": "6f1c…",
     "ring": 0, "vertex": 2,
     "base": [100.00, 200.00], "ours": [100.80, 200.00], "theirs": [100.00, 200.50],
     "tolerance": 0.042, "resolved": null}
  ]
}
```

The plugin fills `resolved` (`"ours"`, `"theirs"`, `"base"` or a coordinate), then `gvc resolve` applies it.

## 13. CLI (`gvc`)

| Command | Purpose |
|---|---|
| `gvc init FILE` | Add and fill `gvc_id` (and accuracy storage) in a GeoPackage |
| `gvc diff A B [--layer L] [--json]` | Vertex-level differences between two versions |
| `gvc merge BASE OURS THEIRS -o OUT [--conflicts C.json]` | Three-way merge |
| `gvc resolve OUT C.json` | Apply resolutions written by the plugin |
| `gvc validate FILE` | Run geometry checks only |

Common flags: `--tolerance` (fixed fallback, m), `--k` (accuracy factor), `--layer` (repeatable).
Exit codes: `0` merged clean, `1` merged with conflicts, `2` error (bad input, schema mismatch, I/O).
Logs go through `slog` to stderr; machine output goes only to stdout or files.

## 14. QGIS plugin (`plugin/`)

```mermaid
sequenceDiagram
  actor U as Surveyor
  participant P as QGIS plugin
  participant G as gvc CLI
  participant F as GeoPackage files
  U->>P: Merge base / ours / theirs
  P->>G: gvc merge base ours theirs -o merged.gpkg --conflicts c.json
  G->>F: read 3 versions
  G->>F: write merged.gpkg + c.json
  G-->>P: exit code (0 clean, 1 conflicts, 2 error)
  P->>F: load merged.gpkg and c.json
  P-->>U: show conflicts on map
  U->>P: pick ours / theirs / base per conflict
  P->>F: write "resolved" into c.json
  P->>G: gvc resolve merged.gpkg c.json
  G->>F: apply resolutions to merged.gpkg
  G-->>P: exit code
  P-->>U: reload merged layer
```

- Dialog to pick base/ours/theirs and an output path; runs `gvc merge` as a subprocess.
- Loads the merged layer and a memory layer of conflict points, styled by kind.
- Conflict panel: list, zoom to, choose ours/theirs/base per conflict, then run `gvc resolve`.
- Targets QGIS 3.x LTR, pure Python. **OPEN:** ship the `gvc` binary with the plugin or find it on PATH.

## 15. Evaluation (`eval/`)

- **Datasets:** real parcel layers (Kenyan cadastre if available) plus synthetic edits generated by script: moves of known size, inserts, deletes, attribute edits, and noise drawn from the stated accuracy.
- **Systems:** vertexsync with accuracy tolerance, vertexsync with fixed tolerance, Geodiff rebase, Kart merge.
- **Metrics:** auto-merge rate; false conflicts (conflicts where truth says none); wrong merges (silently incorrect geometry); runtime and memory vs layer size.
- **Ground truth:** expected merged geometry per scenario, written by the generator and spot-checked by hand.
- **Output:** CSV of results and plots for the thesis. Stage 0 (manual Mergin Maps test) gives the first real conflict file as a reference.

## 16. Sync service (stage 10)

An HTTP service that stores layer versions and runs merges server-side, so surveyors upload edits instead of passing files around. It calls the same `merge` package as the CLI; no merge logic lives in the service.

- **Packages:** `server` (handlers, storage interface) and `cmd/gvcd` (binary, config, wiring). Storage sits behind an interface so handlers are testable without a database.
- **Stack:** Go `net/http`, PostgreSQL with PostGIS, versioned SQL migrations, `slog`, timeouts and graceful shutdown, Docker Compose for app and database.
- **Resources:** project → layer → version (immutable snapshot of a layer) → merge request (base, ours, theirs versions) → conflicts.

| Method and path | Purpose |
|---|---|
| `POST /projects` | Create a project |
| `POST /projects/{id}/layers/{layer}/versions` | Upload a version (GeoPackage) |
| `GET /projects/{id}/layers/{layer}/versions/{v}` | Download a version |
| `POST /projects/{id}/merges` | Merge ours and theirs against base; returns merge ID and status |
| `GET /merges/{id}/conflicts` | List conflicts (same shape as `conflicts.json`) |
| `PUT /merges/{id}/conflicts/{cid}` | Resolve one conflict |
| `POST /merges/{id}/commit` | Apply resolutions and store the merged layer as a new version |

- **Auth:** bearer tokens per user; a user can read and write only projects they belong to.
- **Testing:** handler tests against a fake store; integration tests against a real PostGIS in Docker; the same golden scenarios as section 18.
- **OPEN:** store geometries as PostGIS rows or keep each version as a GeoPackage blob; sync or async merge for large layers; whether the QGIS plugin calls this API, the CLI, or both (decide before stage 8).

## 17. Errors and edge cases

- Different CRS or schema across inputs → `schema` conflict, exit 2 unless `--force`.
- Feature missing `gvc_id` in base → error suggesting `gvc init`.
- Geometry type changed (polygon ↔ multipolygon) → treated as a full replacement; conflict if both sides changed.
- Empty or NULL geometry → attribute merge only.
- Z and M values come from the winning side; they are not merged separately in v1.

## 18. Testing strategy

- Table-driven unit tests per package; core packages need no files.
- `geom`: encode/decode against bytes taken from real `.gpkg` files in `testdata/`, both byte orders.
- `diff`/`merge`: one test per row of the tables in section 9 and per conflict kind.
- Golden-file tests: `testdata/<scenario>/{base,ours,theirs,expected}.gpkg` plus `expected_conflicts.json`.
- Property tests: `merge(base, x, base) == x`; swapping ours and theirs gives the same geometry.
- CI: `go vet`, `go test -race`; benchmark before any performance claim.

## 19. Performance targets (initial guesses)

- 10,000 parcels with about 20 vertices each merged in under 5 s on a laptop.
- Feature join is O(n) with maps; vertex alignment O(m²) per ring is fine at these sizes.
- **OPEN:** spatial index for topology once layers exceed about 50k features.

## 20. Open decisions (summary)

1. Feature identity column (`gvc_id` UUID).
2. Accuracy storage (column, side table or M).
3. Tolerance constant k, fallback and floor, and which accuracy measure (1σ, HRMS, 95%) is stored.
4. Vertex alignment algorithm and the move vs delete + insert threshold.
5. Which position wins when both moves agree.
6. `conflicts.json` schema.
7. Topology scope for v1.
8. Ring orientation enforcement.
9. SQLite driver.
10. How the plugin finds the `gvc` binary, or whether it calls the sync service instead.
11. Sync service storage (PostGIS rows or GeoPackage blobs) and sync vs async merges.

## 21. Roadmap

| Stage | Deliverable | Done when |
|---|---|---|
| 0 | Mergin Maps conflict experiment | Conflict file captured in `testdata/` |
| 1 | `geom` + WKB + GPKG blob | Round-trips real GeoPackage bytes in both byte orders |
| 2 | `gpkg` read/write | Reads a QGIS-made layer and writes an identical copy |
| 3 | Feature-level diff | Correct add/modify/delete on test files |
| 4 | Vertex-level diff | Correct edit scripts; noise within tolerance ignored |
| 5 | Three-way merge | Every row of section 9 covered by tests |
| 6 | Topology + validation | Shared corners stay shared; invalid output flagged |
| 7 | CLI | Commands in section 13 with exit codes |
| 8 | QGIS plugin | Conflicts shown and resolved on the map |
| 9 | Evaluation | Results table vs Geodiff and Kart |
| 10 | Sync service | Endpoints in section 16 pass integration tests against PostGIS; runs with Docker Compose |

## 22. Pick up here

- Stage 1: `DecodeCoord` now rejects short input. Restore exact-byte tests (encode and decode against known bytes) and the short-input test, then WKB with the byte-order flag, tested against bytes from a real `.gpkg` in `testdata/`.
- Settle open decisions 1–3 and 6 before stage 3.
