# Contributing

## Build and test

```
go build ./...
go vet ./...
go test -race ./...
```

CI runs `go vet` and `go test -race` on every push and pull request.

## Guidelines

- Write table-driven tests. Check geometry results against a trusted source (GDAL/OGR, pyproj or real GeoPackage bytes).
- Keep pull requests small and focused on one change.
- Keep package dependencies one-way: `geom` ← `diff` ← `merge` ← `cmd`. `gpkg` only does input and output.
- See [docs/design.md](docs/design.md) before changing the merge model or the conflict format.
