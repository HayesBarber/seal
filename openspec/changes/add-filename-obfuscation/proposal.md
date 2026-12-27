# Proposal

## Why

An encrypted file can still have a descriptive name.

## What Changes

- Hide the basename on request.
- Restore the name without replacing another file.

## Capabilities

### New Capabilities

- `seal-filename-obfuscation` covers Encrypted metadata and macOS rename operations.

### Modified Capabilities

None.

## Impact

Encrypted metadata and macOS rename operations. Apply after add-file-encryption-and-decryption.
