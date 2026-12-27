# Proposal

## Why

Users need to process a tree with one password.

## What Changes

- Walk hidden and visible entries.
- Continue after individual failures and show a spinner.

## Capabilities

### New Capabilities

- `seal-recursive-processing` covers Directory traversal and terminal output.

### Modified Capabilities

None.

## Impact

Directory traversal and terminal output. Apply after add-filename-obfuscation.
