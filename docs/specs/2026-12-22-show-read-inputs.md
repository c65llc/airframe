# Read-only show input provenance

- **Status:** Active; opt-in MCP/Go show implemented, full acceptance open
- **Related:** c65llc/corten#178; c65llc/gantry#207

An optional public show read-input response must capture the actual project/base
provider, source bytes, directory discovery, optional absence and native-consumer
reads from the same load that produced the answer. Record edit versions and token
origins do not certify this closure. Omitted/false queries must preserve legacy
responses, and unsupported/changed/incomplete providers must refuse. Do not
introduce a Corten-only private schema or silently accept unsupported arguments.

First add an optional inward BaseReader/ReadBase contract alongside BaseSource.
It returns the selected FS, original info/diagnostics, provider identity and a
settings revalidator, and retains original provider errors. It must not fetch,
create a cache or change ordinary Base behavior. Vendored reads use the supplied
app filesystem; unsupported providers refuse. Provider owners remain responsible
for closing every owned FS, including failures. Settings are captured by value;
revalidation does not certify source bytes.

Native Git/local adapters, bounded observation recording, native-consumer read
tracking and public opt-in show/context/version/response handling follow as
focused layers. Every adopted read must be accounted for; no partial success.
Required controls include token-reference changes with unchanged record version,
new discovered consumers, both Corten native contexts, Git/local/uncached bases,
original read/cleanup errors, source mutation and exact restoration. No runner,
workflow, dependency or cloud change is implied.

The additive argument is includeInputs, a boolean defaulting to false. The
qualified record appends readInputs with version 1, context.name and the explicit
context.component flag, plus the owned load's sources. Context retains requested
lookup spelling and precedence. Count fenced text and structured content after
escaping against the 8 MiB response bound. Read failures retain typed original
causes in Go and fenced original cause/diagnostic data in MCP; no partial record
or read-input set is returned. Oversized failure details explicitly refuse and
direct the caller to local lint. Source validation and error ownership do not
change the omitted/false response or its existing edit-version semantics.
