# Proposal

## Why

An immediate exit can interrupt an overwrite.

## What Changes

- Handle Ctrl+C at file operation boundaries after password entry.
- Report partial results.

## Capabilities

### New Capabilities

- `seal-interruption` covers Signal handling and command termination.

### Modified Capabilities

None.

## Impact

Signal handling and command termination. Apply after add-recursive-processing.
