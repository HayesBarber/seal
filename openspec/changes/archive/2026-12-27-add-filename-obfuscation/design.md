# Design

## Context

The encrypted payload supports metadata.

## Goals / Non-Goals

Keep the original name confidential and prevent replacement. Defer distribution and crash recovery.

## Decisions

Use crypto/rand for 16 bytes and encode them as hex. Authenticate the basename with the contents. Validate one local component before use. Check the destination before writing. Use macOS exclusive rename after the write to prevent replacement during a race.

## Risks / Trade-offs

A late rename failure can leave transformed bytes at the old path. Report this state separately from a preflight conflict. Assume exclusive access during processing.
