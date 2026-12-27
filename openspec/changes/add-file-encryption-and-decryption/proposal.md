# Proposal

## Why

Users need to protect a file without a separate cleanup step.

## What Changes

- Encrypt and decrypt one file in memory on macOS.
- Check the original size and verify data before an overwrite.

## Capabilities

### New Capabilities

- `seal-file-encryption-and-decryption` covers Go module, file format and file operations.

### Modified Capabilities

None.

## Impact

Go module, file format and file operations. Apply first. Build from source on macOS.
