# Proposal

## Why

A script that records a pseudo-terminal can save every spinner frame. Users need a way to keep errors and totals visible without recording the animation.

## What Changes

- Add `--no-progress` to encrypt and decrypt.
- Suppress the directory spinner on request. Keep automatic terminal detection as the default.
- Keep password prompts, diagnostics, summaries and exit codes.

## Capabilities

### New Capabilities

### Modified Capabilities

- `seal-cli`: Accept the flag and describe it in command help.
- `seal-recursive-processing`: Give the flag priority over terminal detection.

## Impact

Update the command options and spinner control in main.go. Extend parser, help and terminal tests with the existing Go dependencies.
