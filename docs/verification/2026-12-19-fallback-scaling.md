# Consumer fallback scaling verification

- **Related:** #305, #311, #297
- **Baseline:** `61c7d137` (unchanged scanner and timing test)

The unchanged `TestFallbackBound` passed once in 0.52 s during a serialized
profile run. Go's CPU profile sampled 510 ms, with regex matching at 54.9%
cumulative, `cssVars` at 9.8% and `fallbackEnd` at 5.9%. The allocation profile
attributed 238.19 MiB across the test, with reference construction at 18.29%
and diagnostic construction at 17.02% flat. This is consistent with the
previous profile in #311, and the earlier intermittent wall-clock failure did
not reproduce in this run. It does not establish that any one operation caused
every historical failure.

A new regression counts the actual logical bytes presented to each fallback
search. Instrumenting the old algorithm first failed: 81,201 byte inspections
for 801 bytes of quote-dense input, exceeding the eight-pass bound of 6,408.
The primary loop searched for the same line ending for each quoted pair.
Cache the line end for the current source line; keep the same recovery,
truncation, quote and nested-parenthesis semantics.

For one fallback window, UTF-8 clipping takes at most one pass, the main loop
at most one pass, and cached newline lookups at most one pass. Successful
quote searches skip their matched ranges; these are disjoint. At most two
unmatched quote searches occur per line (one per quote character). The line
and delimiter recovery scans each take at most one pass. The sum is bounded
by eight times the window length, including clipping, and the window is still
limited to 4,096 bytes per reference. Counters charge every byte examined up
to a successful search or the full range for a failed search. Every reference
receives the same bounded search. The measured 1,500-group and 6,000-group
fixtures required 6,177,939 and 24,956,439 logical byte inspections (4.04×);
the deterministic regression allows at most 5× and maintains the original
24,002 diagnostics and references, source text and multiline closing checks.
The old timing decision could fluctuate with CPU scheduling, allocation and
regex matching across the complete pipeline; the new assertion tests the
fallback complexity directly. All consumer tests passed after the fix.

The separate `BenchmarkFallbackScan` measures the complete project loading
and scanning path at both sizes, including allocations, without treating the
scheduler's relative timings as an algorithmic correctness assertion. Run it
with `go test ./internal/consumer -run '^$' -bench '^BenchmarkFallbackScan$' -benchmem`.
No consumer rule severity, fallback byte limit, retained diagnostic assertion
or output threshold was weakened. This change checks scanner behavior only;
Corten's running native apps remain the separate acceptance in #297.
