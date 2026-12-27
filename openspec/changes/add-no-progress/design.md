# Design

## Context

The directory walk stops and restarts the spinner around prompts and diagnostics. The interruption handler also needs safe cleanup when the spinner is idle.

## Goals / Non-Goals

**Goals:** Use one decision for all spinner updates during a walk.

**Non-Goals:** Quiet mode, password automation and changes to file selection are outside this change.

## Decisions

- Bind a Boolean option to each command request. A global variable could affect later calls in the same process.
- Pass the option to the spinner constructor. Reuse the existing empty callback when the user disables progress. This handles both start and stop calls.
- Keep the diagnostic writer active. Discarding stderr would also discard errors and totals.

## Risks / Trade-offs

- A short test can finish before the first frame appears. → Use the existing pseudo-terminal library and wait for a frame in the default case.
- A terminal can convert line endings. → Check for spinner frames and erase sequences separately from normal line endings.
