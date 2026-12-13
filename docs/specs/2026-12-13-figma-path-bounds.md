# Bound native path expansion

Fix #246, part of #145. Native JSON byte/record/depth limits do not bound copies of shared group prefixes. Limit native relative file paths, variable paths, mode names and alias paths to4096 UTF8 bytes. Check variable paths before Join or retention, alias references before splitting, and shorten error locations without copying oversized paths. Limit total retained variable path bytes to64MiB across the export, passing remaining budget into each mode parser. Bound explicitly mapped canonical names before regex validation. These are importer resource limits, not claims about Figma's own name limits.

Keep existing file/total input bytes, records, group depth and normal Unicode/group/alias behavior. Errors identify the source and recommend shorter names, a closer collection root or smaller selections. No partial document, writes, dependency or generated fixture changes.
