# Design

## Context

Direct writes have no rollback mechanism.

## Goals / Non-Goals

Stop safely on an interactive interrupt. Defer distribution and crash recovery.

## Decisions

Use os/signal to record cancellation. Check it before each overwrite and between entries. Keep the write and rename together. Use term.ReadPassword. Register the signal handler after successful password entry. During the prompt, the operating system handles Ctrl+C. Flush output before returning 130 from the command.

## Risks / Trade-offs

A forced exit or power failure can damage data. Test with controlled signals at operation boundaries.
