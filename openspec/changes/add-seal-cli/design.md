# Design

## Context

The first change provides file operations.

## Goals / Non-Goals

Keep passwords out of arguments and logs. Defer distribution and crash recovery.

## Decisions

Use Cobra with exact argument counts and interspersed flags. Use x/term on a terminal descriptor for hidden input. Inject the prompt and streams for tests. Delay input until selection completes. Use a shared result counter to support later traversal.

## Risks / Trade-offs

A redirected stream can hide prompts. Check terminal access before input. Test terminal restoration in a pseudo-terminal.
