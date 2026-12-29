# Proposal

## Why

Seal runs scrypt for each file. In a test with 55 small files, one calculation per command reduced encryption time from 7.11 seconds to about 0.87 seconds.

## What Changes

- Run scrypt once when encryption starts on the first eligible file. Keep work factor 18.
- Give each file a separate random key. Include the protected batch key in each file so users can open it independently.
- Reuse the recovered batch key during recursive decryption.
- **BREAKING** Replace the pre-release file format. Seal will reject files from earlier builds and preserve them on disk.

## Capabilities

### New Capabilities

### Modified Capabilities

- `seal-file-encryption-and-decryption` — Specify the new format and independent file access.
- `seal-recursive-processing` — Share key derivation across workers.

## Impact

Update the codec, command state, file transfer, memory guidance and tests. Keep the existing CLI and age library. Exposure of the batch key gives access to all files from that command.
