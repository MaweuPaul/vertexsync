# Research brief (2026-12)

## 1. Prior art — confirms the gap

- **Geodiff (Mergin Maps):** diffs GeoPackages row-by-row; rebase auto-merges
  different rows, same-row/same-value edits go to a conflict file. Unit = row/feature.
- **Kart:** Git-like branching for GeoPackage; conflicts reported as
  `layer:feature:<feature_id>` — again feature-level, manual `kart resolve`.
- **Gap:** neither inspects geometry. Same-feature, non-overlapping vertex edits
  conflict unnecessarily. No published tool found doing vertex-level 3-way merge.

Sources: merginmaps.com/docs/manage/synchronisation · github.com/MerginMaps/geodiff ·
docs.kartproject.org (command reference, GPKG working copy)

## 2. Feature identity — do NOT trust `fid`

- GeoPackage requires `INTEGER PRIMARY KEY AUTOINCREMENT` (OGC §2.1.6); QGIS
  names it `fid` by default.
- QGIS export/save regenerates `fid` values; split/merge/delete+re-add renumbers.
  So `fid` is stable only if the same file is edited in place.
- **Recommendation:** require/mint a stable UUID column (e.g. `gvc_id`, TEXT PK
  alongside `fid`). Match on it; fall back to `fid` only with a warning.
  This is a design decision to confirm, and testable in stage 0.

## 3. Vertex matching tolerance — accuracy-based is defensible

- Survey practice: two observations of the same point within tolerance are
  recorded as one point (e.g. WA GPS guidelines: 4.6 cm max RTK residual).
  GNSS classes: horizontal accuracy 1–2.5 cm (NGS-92, 95%).
- **Recommendation:** per-vertex tolerance = f(recorded accuracy), e.g.
  `dist(a,b) <= k * sqrt(acc_a² + acc_b²)`, k≈1–2; fixed tolerance as fallback.
  Eval must beat fixed-tolerance baseline on false-conflict rate — that
  comparison is the thesis experiment.
- Open: WKB stores x,y(,z,m) only → accuracy must live in a side column/table
  (`vertex_accuracy`) or per-feature metadata. Decide in design doc.

## 4. Implication for stages

1. Stage 0 still worth doing: capture Geodiff conflict file as ground truth.
2. `conflicts.json`: typed conflicts per vertex, not per feature (design next).
3. Eval (stage 9): same edits → Geodiff vs Kart vs vertexsync; metrics =
   auto-merge rate, false conflicts, correctness vs hand-checked truth.
