package apispec

// The vendored spec, api/openapi.oas.json. To move to a newer spec, run
// `go run ./internal/apispec/cmd/apispec fetch -o api/openapi.oas.json`, copy
// the version and checksum it prints here, update coverage.yaml until
// `make api-coverage` passes, and run `make generate`.
const (
	PinnedVersion = "4.6.1"
	PinnedSHA256  = "ba2ab338aa3ecb68948aefa5514d56d22df933422b9d8b5b25f17569e0d3e259"
)
