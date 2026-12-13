module github.com/c65llc/airframe

go 1.27

toolchain go1.27.4

// v0.23.0 committed a file path with ×, which the Go module proxy cannot zip
// (fixed in v0.24.0 by #263).
retract v0.23.0

require (
	github.com/bmatcuk/doublestar/v4 v4.10.7
	github.com/rogpeppe/go-internal v1.16.0
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3
	github.com/stretchr/testify v1.12.1
	go.yaml.in/yaml/v3 v3.0.6
	golang.org/x/text v0.14.0
)

require (
	golang.org/x/sys v0.26.0 // indirect
	golang.org/x/tools v0.26.0 // indirect
)
