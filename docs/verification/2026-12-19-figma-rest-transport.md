# Figma Variables transport verification

- **Related:** #147
- **Status:** Local transport layer

The failing-first tests expected a client that did not exist. The implemented
client now uses the documented Variables REST routes and a single batch
request, validated file keys, a bounded JSON response, an environment-supplied
credential boundary and a redirect refusal.

Local fake-server tests exercise successful collection/create, variable update
and alias payload transport, identity results, forbidden and unauthorized
responses, a numeric Retry-After and a bounded retry budget, cancellation,
oversized or malformed data and secret-free error messages. No real Figma
files or credentials were used. The package has 100% statement coverage with
race tests, and vet and golangci-lint pass.

The adapter and planner still need independent semantic create/update/rename
and alias tests; the CLI environment lookup, config, dry-run and actual
Enterprise account compatibility remain to be verified.

An additional failing-first diagnostic-format test found that formatting the
client struct directly could include its credential. Both normal and debug
representations of the client and its typed errors now surface fixed safe
messages, while error matching still retains the original cause. Full package
race tests retain 100% statement coverage.
