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

The initial port used Gantry commit
1ad8a45940f0b7b30b05e8601a01a0769604f199, internal/readinputs. prefix.go and
stat.go retain that implementation; readinputs.go now bounds directory iteration
before collecting listings, using the remaining capture budget or previous
membership plus one when sealing. Unbounded ReadDirFS shortcuts are not invoked.
Opaque provider implementations remain responsible for honoring bounded SDK
requests. The additional sub.go adapter retains observed file/directory/stat
operations through fs.Sub. Streaming remains refused.

The original generic tests retain their assertions, with extra directory quota,
no-progress, overproduction and cleanup controls. airframe_test.go exercises the
real project loader, component report and native scan; sub_test.go covers SDK
subtree metadata and mutation. Maintain shared observation semantics when
bringing these corrections back to Gantry.

This package is a recording primitive. Public opt-in show responses, provider
wrapping/ownership, complete producer source descriptors and final same-load
sealing are separate integration work; importing it alone supplies no source
provenance guarantee.
