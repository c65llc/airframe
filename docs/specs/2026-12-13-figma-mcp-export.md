# Read-only Figma agent export

Part of #150 and #144. Add airframe_figma_export to MCP and the app agent
catalog. Return native JSON/IMPORT.md as text by project-relative output path,
plus the existing emitter diagnostics (including skipped token names/reasons).
A platform argument selects one configured Figma platform; automatic selection
requires at most one and uses the default Figma projection if none is configured.
Preserve configured filters/options and the full project platform context used
to derive WEB/iOS/ANDROID code bindings. A dedicated `emit.BuildFigma(p, platform)`
build boundary returns only the selected Figma files and their diagnostics. Never emit other formats, write files or
call the network. Refuse project errors and emitter errors without partial files.
Use the server's standard untrusted-data fences and audit log, also in read-only
mode and the app's memory host. Drift and import tools remain separate layers.
