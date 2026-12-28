# Design

## Context

file.go uses WriteAt and Truncate on the source. codec.go holds full buffers. main.go processes one file at a time and installs cancellation after password entry.

## Goals / Non-Goals

Keep memory for file data independent of input size. Preserve the SEAL v1 format and password rules. Exclude resume, secure erasure and rollback of completed deletions.

## Decisions

1. Open the source for reading. Retain link checks and record identity, size and modification time. Read only the bounded header for state detection. Use 64-bit length calculations.
2. Stream the existing prefix, age payload and filename fields through bounded buffers. Close the encryption writer to emit the final tag. Read decryption through authenticated EOF. A second pass would double input reads.
3. Create a unique mode 0600 temporary file beside the source. Reserve names of the form .seal-tmp-<32 lowercase hex digits>. Skip these entries on traversal. Validate stored basenames before use. Recheck the source after transfer. Sync and close the output. Use RenamexNp with RENAME_EXCL to prevent replacement even after a concurrent create. Retry random collisions only. Sync the directory before allowing deletion. Report sync failures and retain the source.
4. Return the published path and source snapshot to the command handler. WalkDir reads directory entries before processing children. Collect successful records until processing ends. Clear the spinner and request consent once through the terminal. Default to keep on empty input or EOF. Check cancellation before each removal. Use Lstat to reject links and compare the original snapshot immediately before unlink. Check that the published output still exists with its recorded identity and metadata.
5. Check cancellation between chunks and before publication. Discard unfinished work on error. Once rename succeeds, count the output even if cancellation follows. Stop further deletions on interruption.

## Risks / Trade-offs

- Both copies need space until cleanup. The deletion list grows with file count.
- A crash can leave private plaintext. Report cleanup failures. Never delete unknown temporary files automatically.
- A path can change between inspection and unlink. Metadata checks cannot detect every edit. Use a stable directory during cleanup.
- Keeping a plaintext source exposes its original name even with obfuscation.

## Migration Plan

Test existing ciphertext fixtures before release. Update scripts to read the reported output and handle conflicts. Keep both copies during rollback. Older binaries retain the size limit.

## Open Questions

None.
