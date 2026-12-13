# Observe native identity changes

Part of #145, depending on the native value/proof stack and #236. Plan selected-file identity lock bytes from the value draft's private native records, never mutable public mapping evidence. Store only observed variable IDs; deduplicate consistent modes and reject contradictory observations. Learn a published alias key only when its named target is also present with a local ID in the same selected export cohort and maps to the same canonical token. Preserve foreign-file identities and styles. Do not treat a published alias placeholder as a selected file's local variable ID.

The caller must establish the native export/file-key pairing; native exports do not prove their own file key. This function does not write, check final values/metadata, authorize writes or prevent stale-preview conflicts. Unobserved IDs/keys are never invented.
