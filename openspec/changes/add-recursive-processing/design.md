# Design

## Context

The CLI can process one file and report its result.

## Goals / Non-Goals

Bound memory and avoid repeat visits. Defer distribution and crash recovery.

## Decisions

Use filepath.WalkDir and process entries serially. Read directory entries before renaming children. Reuse a lazy password provider and buffers. Route spinner updates and diagnostics through one writer.

## Risks / Trade-offs

Hidden repositories can become unusable. Document the scope in help. Keep tests in disposable directories.
