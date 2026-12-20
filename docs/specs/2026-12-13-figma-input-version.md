# Bind previews to consumed native input bytes

Part of #145. The stale-preview guard must identify the exact native JSON files/bytes consumed by value planning, including unknown metadata and whitespace. Record per-file digests during the bounded reader's original reads; seal a deterministic version in the value draft. Do not reread files to calculate the version after parsing. Include relative file paths and length-framed digest records, sorted by path, so input argument ordering does not change the version. Non-JSON files ignored by the reader do not affect it.

Expose a read-only InputVersion method; nil/unplanned drafts return empty. This fingerprint is evidence, not write authorization or proof of file-key ownership. Subsequent adapters must bind source state, options and the complete proposal and replan before writes. No filesystem writes or added dependencies.
