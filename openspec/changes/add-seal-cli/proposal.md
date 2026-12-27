# Proposal

## Why

Users need a buildable command and a stable interface before file operations become available.

## What Changes

- Initialize the Go project for a macOS source build.
- Define encrypt, decrypt, path validation, help and command-specific flags in Cobra.
- Test command selection without accessing user files.

## Capabilities

### New Capabilities

- `seal-cli` defines the build and command syntax.

### Modified Capabilities

None.

## Impact

Apply first. This change adds the Go module, Cobra dependency, executable entry point, tests and source build instructions.
