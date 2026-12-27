# Design

## Context

The repository has a license and OpenSpec configuration. This change establishes the executable.

## Goals / Non-Goals

Build and test the command interface independently of file operations. Defer password input and file access to the second change.

## Decisions

Use the module path github.com/HayesBarber/seal and a root main package. Keep exit handling in main so tests can execute a fresh Cobra command with separate output streams.

Register encrypt and decrypt explicitly. Disable Cobra’s default completion command to keep the command list small. Register recursion on each operation and obfuscation only on encrypt. Use interspersed flags and validate one argument after flag parsing. Detect the invalid decrypt option in the flag error handler.

Pass the operation, path and options to an injected handler. Tests can inspect the request without opening the path. Until each operation or option has an implementation, return an unavailable error on stderr and exit nonzero before any prompt or write. Identify pending behavior in help.

## Risks / Trade-offs

A successful placeholder could mislead users. Test the built executable against a disposable file and verify that it reports failure and preserves the bytes.
