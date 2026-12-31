# Proposal

## Why

Seal needs a stable file format before the Zig commands can write user files. A byte-level specification lets an independent reader verify each record and detect incomplete files.

## What Changes

- Define version 1 with a public header, encrypted metadata and authenticated data records.
- Derive one symmetric key per batch with scrypt. Use XChaCha20-Poly1305 for each record.
- Keep the last data record short. The file length reveals the exact content size.
- Require independent test vectors and failure tests before the CLI uses the format.
- Exclude Go file compatibility, password prompts, file replacement and directory traversal.

## Capabilities

### New Capabilities

- `seal-file-format`: Encode, authenticate and decode a Seal version 1 stream.

### Modified Capabilities

None.

## Impact

Add modules under `src/codec/` with inline tests. Use the Zig standard library. Keep the ZLI command interface unchanged.
