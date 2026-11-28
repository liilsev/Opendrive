# Upload Destination Routing

The first Opendrive routing policy is implemented in `internal/opendrive`.

## Contract

- Only enabled, healthy storage candidates with upload capability are eligible.
- When capacity is known, free bytes must be non-negative and at least the upload size.
- Unknown capacity is excluded by default; a caller must explicitly opt in.
- An eligible user-selected destination takes precedence over automatic routing.
- Automatic selection prefers the greatest verified free capacity. Ties use lower user priority, then stable storage ID ordering.
- The planner makes a decision only. It does not initialize a driver, upload bytes, mutate files, or persist a task.

## Integration boundary

The current OpenList storage model is administrator-managed and has no per-user connected-account ownership model. Therefore this pure routing package is not yet exposed as a public API and must not be wired to untrusted client-supplied storage IDs. The next integration work must first establish tenant-safe account ownership and a trusted source of fresh quota/capability observations.

## Tests

The package includes unit tests for largest-capacity selection, explicit destination preference, unhealthy destination rejection, unknown capacity handling, insufficient capacity, and invalid file sizes. Run the package tests in a Go development environment with:

```sh
go test ./internal/opendrive
```
