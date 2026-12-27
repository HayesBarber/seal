# Design

## Context

The CLI provides a validated request and an operation handler.

## Goals / Non-Goals

Keep the file identity and bound allocations. Defer distribution and crash recovery.

## Decisions

Use Go and a maintained password encryption library such as filippo.io/age with its scrypt recipient. Use a versioned seal identifier and a bounded encrypted metadata field. This permits a basename later. Check the public envelope structure before a skip. Read through authenticated EOF before release. Bound password derivation costs and input sizes before allocation. Open once with no link following. Check the descriptor type and link count. Write from offset zero and truncate to the exact result length.

Use x/term for hidden input from a terminal. Inject the password prompt for tests. Check file eligibility before requesting a password. Send prompts and summaries to stderr. Reject directories without recursion. Keep directory traversal and obfuscation unavailable until their changes. Ignore recursion for a single file.

## Risks / Trade-offs

An overwrite can fail after the first byte. Document the risk and advise backups. A temporary replacement would change file identity. A damaged identifier can resemble ordinary data. A routine skip cannot certify integrity. Measure peak memory and clear reusable buffers.
