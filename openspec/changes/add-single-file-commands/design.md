# Design

## Context

The ZLI root command currently prints help. The stream codec accepts readers and writers. It can emit verified chunks before it detects a subsequent error. The caller must control access to this output.

## Goals / Non-Goals

**Goals:** Complete a single-file round trip on macOS. Preserve both inputs. Bound memory use independently of file size.

**Non-Goals:** Delete sources, process directories, restore permissions or change the version 1 format.

## Decisions

### Commands and terminal

Register encrypt and decrypt in src/commands/root.zig. Put each handler in its own file under src/commands/. Use src/util/password.zig for terminal access. Open the controlling terminal and save its settings before disabling echo. Restore settings on each exit path. Handle interrupts during prompts as well as transfers. Clear owned password buffers after the batch ends.

### Transfer

Use src/files/transfer.zig for shared file operations. Pass the I/O interface from main. Open the parent directory once. Check the final path component without following links. Open the input without following links or blocking on a FIFO. Verify the open file identity and type before prompting.

Create a unique sibling with exclusive creation and mode 0600. Append `.seal` to the full source basename by default. For `encrypt -o`, encode 16 random bytes as 32 lowercase hexadecimal digits. Use these digits as the complete filename.

 Pass the source basename and size to the writer. For decryption, use the basename that the codec returns after it verifies EOF. Reject a destination that resolves to the source.

### Publication

Flush, sync and close the temporary output. Compare the source device, inode, size, modification time and change time against the initial snapshot. Check the open handle and the path. Check cancellation before the exclusive rename. Use the macOS exclusive rename operation through the Zig I/O backend. A destination conflict must preserve the existing entry. Retry a name collision only for `encrypt -o`. Fail on a conflict during default encryption or decryption.

After the rename succeeds, retain the published file even if reporting fails. Report that the output exists if a later operation fails. Remove only an unpublished temporary file during cleanup. Keep the source in all paths.

## Risks / Trade-offs

- A restore can conflict with the retained original. Move the encrypted copy to an empty directory to test a round trip.
- Snapshot checks can miss a concurrent edit after the last check. Keep the source and require exclusive access from the user during the operation.
- A forced process exit can leave a private temporary file. Automatic recovery after a crash is outside this change.
- Tests must use isolated directories and a pseudo-terminal. Use controlled failure points for write, sync and rename errors.
