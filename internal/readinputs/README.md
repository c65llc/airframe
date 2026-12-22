# Read input observations

Internal synchronous source-observation view for an owned project or base load.
It captures copied file/prefix bytes, complete directory discovery, optional
absence and portable metadata fields actually consumed. Seal revalidates the
observations and returns a deep copy; it is optimistic validation, not a
transaction. The view borrows its filesystem; the caller retains ownership.

Use New(source), pass the view through every loader/report reader, then Seal
only after all consumers have finished. Streaming Open and unsupported metadata
poison the read set. Limits are 8 MiB/file, 64 MiB total bytes, 4096 observations,
16384 directory entries and 1024-byte paths. Any incomplete or changed read
refuses sealing. Original read/close failures remain available through Unwrap.
Do not share a view across requests or goroutines. No configuration or runtime
dependency is required. Run go test ./internal/readinputs for development.

The three implementation files are byte-identical to Gantry commit
1ad8a45940f0b7b30b05e8601a01a0769604f199, internal/readinputs. Its four generic
test files differ only in their module import. Maintain semantic parity when
fixing shared observation behavior; do not invent producer-specific meanings
for the same version-1 fields. airframe_test.go additionally exercises this
repository's real project loader, component report and native consumer scan.
The additional sub.go adapter preserves those observations through fs.Sub,
including StatFS; generic SDK subtrees would fall back to unsupported streaming.
sub_test.go covers subtree metadata, nested discovery, mutation and invalid
operations. Keep this shared gap visible when bringing the fix back to Gantry.

This package is a recording primitive. Public opt-in show responses, provider
wrapping/ownership, complete producer source descriptors and final same-load
sealing are separate integration work; importing it alone supplies no source
provenance guarantee.
