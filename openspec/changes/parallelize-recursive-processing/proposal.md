# Proposal

## Why

Sequential encryption took 21.56 seconds for 48 files on the test Mac. Four workers reduced the median to 6.10 seconds.

## What Changes

- Run up to four file operations concurrently during recursive encryption and decryption.
- Add `--jobs N` to select the limit. Use one for sequential processing.
- Keep each file independently decryptable. Count completed operations across all workers on interruption.

## Capabilities

### New Capabilities

### Modified Capabilities

- `seal-cli` adds the worker limit to both commands.
- `seal-recursive-processing` bounds concurrent file operations.
- `seal-interruption` accounts for concurrent transfers during cancellation.

## Impact

Update command parsing, directory traversal, terminal feedback, cancellation and tests. Four workers used about 2 GiB at peak. Keep the existing file format and dependencies.
