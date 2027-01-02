# Proposal

## Why

Seal can process version 1 streams. Users need commands to encrypt one file and restore it with its original name. Both operations must keep the source.

## What Changes

- Add `seal encrypt [-o] <file>` and `seal decrypt <file>` on macOS.
- Read passwords from the terminal with echo off. Confirm the password for encryption.
- Append `.seal` to the original filename by default. With `-o`, use a random filename without an extension.
- Restore the authenticated basename in the encrypted file's directory on decryption.
- Publish a complete output only if its destination is free. Keep the source on success, failure and cancellation.
- Defer source deletion, batch processing and recursive traversal to later changes.

## Capabilities

### New Capabilities

- `single-file-commands`: Process one regular file, preserve the source and report the output path.

### Modified Capabilities

None.

## Impact

Add ZLI subcommands, a shared terminal prompt and a file transfer module. Reuse the seal-file-format codec. The original and the output require space on disk at the same time.
