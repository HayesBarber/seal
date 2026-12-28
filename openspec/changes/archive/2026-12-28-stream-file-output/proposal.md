# Proposal

## Why

A failed overwrite can destroy the only copy of a file. Seal also loads the entire file into memory and rejects data above 256 MiB.

## What Changes

- **BREAKING** Write each result to a separate file. Append `.seal` or use an extensionless random name. Restore stored names and support older files.
- Stream both operations without a fixed file size limit. Publish only complete results. Preserve existing destinations.
- **BREAKING** Keep sources by default. Ask once after processing. Accept `-y` or `--yes` for automatic deletion of successful sources after verification.
- **BREAKING** Cancel pending deletion on Ctrl+C. Report completed outputs and keep failed inputs.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `seal-cli` defines deletion consent and help.
- `seal-file-encryption-and-decryption` defines streaming, integrity checks and source deletion.
- `seal-filename-obfuscation` defines output names and conflicts.
- `seal-interruption` defines cancellation during transfer and deletion.
- `seal-recursive-processing` defines selection and cleanup after partial success.

## Impact

Update the Go codec, file operations, command handler, directory walk and tests. Reuse age and macOS exclusive rename. Scripts must use the new output paths. Allow disk space for both copies until cleanup.
