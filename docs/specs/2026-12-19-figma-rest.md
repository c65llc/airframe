# Figma Variables REST synchronization

- **Status:** Implementation layers
- **Related:** #147, #145, #146

The CLI's HTTP transport uses the Figma Variables REST API's fixed HTTPS
origin. `GET /v1/files/:key/variables/local` retrieves local and referenced
remote metadata, while `POST /v1/files/:key/variables` accepts an atomic batch
of collection, mode, variable and value changes. Read access requires the
`file_variables:read` scope; editing requires an eligible Enterprise seat,
file edit permission and `file_variables:write`. Other plans can use the
interactive suite plugin. These are documented in the
[Variables endpoints](https://developers.figma.com/docs/rest-api/variables-endpoints/)
and [access requirements](https://developers.figma.com/docs/rest-api/variables/).

The CLI obtains its PAT from `FIGMA_TOKEN` at command execution. No config file,
project snapshot, diagnostic or dry-run plan contains the credential. The
transport validates the file key, disallows redirects, bounds request and
response sizes, and reports fixed actionable failures without repeating API
response bodies. It respects integer-second `Retry-After` on an explicit 429
response, with one automatic retry when the delay is at most 60 seconds.
Longer provider waits and a second 429 require a later invocation. A connection
failure or other ambiguous POST response requires checking the current file
state before sending another batch. See [Figma rate limits](https://developers.figma.com/docs/rest-api/rate-limits/).

The pull adapter translates validated Variables metadata into the existing
versioned import contract. The push planner compares the project projection
with current variables using recorded file, collection, mode and variable
identities. It reports proposed changes and temporary alias references in a
stable plan before execution, using one atomic POST where supported.
Remote or outside-ownership records are excluded from mutation. A dry run
reads current metadata and does not POST or change the local lock.
Successful writes resolve assigned IDs from the returned metadata before
updating the local identity lock.

The web, desktop and VS Code entry points remain offline. Actual REST payload
mapping, ownership rules, snapshots, config and CLI integration are subsequent
implementation layers; only the transport contract is verified in the first
layer. No Enterprise credentials are needed for the recorded fake-server
tests.

## Native local metadata adapter

The transport provides the `meta` object returned by `GET local variables`.
Decode its collections, modes and variables once, checking the provider's exact
field names, unique identities, local membership, default mode, and completeness
of every included variable's mode values. Keep remote, deleted and extension
records available for identification without flattening them into an ordinary
local collection. Explicit collection selection accepts local collection names;
requesting an extension fails with actionable guidance. A local alias to an
excluded, remote, deleted, absent or different-type target fails the export.

The pull representation uses the existing native import folder, with one
collection folder and one `<mode>.tokens.json` per mode. It carries native
variable IDs, scopes, code syntax, descriptions and hidden flags. FLOAT maps to
a DTCG number, COLOR to sRGB components with alpha, STRING to text, and BOOLEAN
to a Boolean. The existing importer may report unsupported native Boolean or
other canonical type choices. Same-collection aliases are dotted DTCG references;
cross-collection aliases carry the actual target variable and collection IDs and
a concrete default-mode fallback. Their contextual meaning comes from the
preserved alias when the importer resolves every mode. Aliases with cycles,
ambiguous composed colors, literal strings that resemble DTCG reference syntax,
or invalid payloads are refused rather than translated to incorrect values.
The documented POST body ceiling is four million bytes, enforced before network
access. Temporary identity and push planning remain a subsequent layer.
