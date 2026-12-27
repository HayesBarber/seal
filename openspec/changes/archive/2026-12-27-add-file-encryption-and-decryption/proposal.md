# Proposal

## Why

Users need to protect a file without a separate cleanup step.

## What Changes

- Encrypt and decrypt one file in memory on macOS.
- Check the original size and verify data before an overwrite.

## Capabilities

### New Capabilities

- `seal-file-encryption-and-decryption` covers the file format, password prompts, file operations and results.

### Modified Capabilities

None.

## Impact

Apply after add-seal-cli. Connect the existing commands to single-file operations and add terminal input and encryption dependencies.
