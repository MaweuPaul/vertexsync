# vertexsync design

Status: draft, 2026-12-16. Items marked **OPEN** are undecided.

## 1. System context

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

## 2. Package dependencies

Arrows point from a package to what it imports. `gpkg` does all file I/O, so everything else is testable in memory.

```mermaid
flowchart TD
  cmd[cmd/gvc] --> merge & gpkg & validate
  merge --> diff & topology
  diff --> geom
  topology --> geom
  validate --> geom
  gpkg --> geom
```

## 3. Data model

```mermaid
classDiagram
  class Point { X float64; Y float64 }
  class LineString { Points []Point }
  class Polygon { Rings []LineString }
  class Feature { ID string; Geom Polygon; Attrs map; Accuracy []float64 }
  class Layer { Name string; Features map~ID~Feature }
  class Conflict { Kind; FeatureID; VertexIndex; Base; Ours; Theirs }
  Polygon *-- LineString
  LineString *-- Point
  Feature --> Polygon
  Layer *-- Feature
```

- Ring 0 is the exterior; the rest are holes. Rings are closed (first point = last).
- **OPEN:** where accuracy lives. WKB holds only x,y(,z,m), so a side column or a `vertex_accuracy` table is needed.

## 4. Merge pipeline

```mermaid
flowchart TD
  R[Read 3 GeoPackages<br/>gpkg] --> F[Match features by stable ID<br/>diff]
  F --> A[Per feature: added / deleted / changed]
  A --> VX[Match vertices within tolerance<br/>diff]
  VX --> MG[3-way merge per attribute and vertex<br/>merge]
  MG --> TP[Fix shared boundaries<br/>topology]
  TP --> VL[Check closed rings, no self-intersection<br/>validate]
  VL --> W[Write merged.gpkg + conflicts.json<br/>gpkg]
```

## 5. Vertex matching rule

Two vertices are the same point if

`dist(a, b) <= k * sqrt(acc_a² + acc_b²)`, with k ≈ 1–2,

falling back to a fixed tolerance when accuracy is missing. **OPEN:** value of k; fallback value. The thesis experiment is comparing this against a fixed tolerance on false-conflict rate.

## 6. Per-vertex merge decision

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

"Same" and "≈" both use the tolerance in section 5.

## 7. Conflict types (draft)

| Kind | Meaning |
|---|---|
| `move_move` | Both sides moved the same vertex to different places |
| `move_delete` | One side moved a vertex the other deleted |
| `insert_insert` | Both inserted different vertices in the same segment |
| `attr_attr` | Both changed the same attribute to different values |
| `feature_delete_edit` | One side deleted a feature the other edited |
| `invalid_result` | Merge was clean but validation failed |

**OPEN:** final `conflicts.json` shape. Draft:

```json
{"layer": "parcels", "conflicts": [
  {"kind": "move_move", "feature_id": "6f1c…", "ring": 0, "vertex": 2,
   "base": [100.00, 200.00], "ours": [100.80, 200.00], "theirs": [100.00, 200.50]}
]}
```

## 7b. Plugin flow

![plugin sequence](diagrams/06-plugin-sequence.png)

Rendered PNGs and Mermaid sources for every diagram are in `diagrams/`.

## 8. Open decisions

1. Feature identity: stable UUID column (e.g. `gvc_id`) instead of `fid`. Recommended in `research.md`.
2. Accuracy storage and the tolerance formula (sections 3 and 5).
3. `conflicts.json` format (section 7).
4. How vertex insertions are aligned (index-based vs nearest-segment matching).

## 9. Pick up here

- Stage 1 (`geom`): make `TestDecodeCoordShortInput` pass, then WKB with the byte-order flag (GDAL/QGIS write little-endian), tested against bytes from a real `.gpkg` in `testdata/`.
- Commit `geom/` and `docs/` once tests are green.
- Settle the open decisions above before stage 3.
