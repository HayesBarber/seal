# Tasks

## 1. Format and keys

- [x] 1.1 Add public header and private metadata parsing in src/codec/format.zig. Register inline tests in src/main.zig. Check invalid lengths, duplicate fields, unsafe names and unsupported versions. Run zig build test and commit with this checkbox update.
- [x] 1.2 Add batch key derivation and record authentication in src/codec/crypto.zig. Test fixed inputs, counter byte order and key reuse per salt. Run zig build test and commit with this checkbox update.

## 2. Stream processing

- [x] 2.1 Write streams with bounded buffers. Check empty inputs, 65535, 65536 and 65537 bytes, and mismatched source sizes. Run zig build test and commit with this checkbox update.
- [x] 2.2 Read streams and require exact EOF. Test wrong passwords, altered headers, damaged tags, reordered chunks, truncation and appended bytes. Run zig build test and commit with this checkbox update.

## 3. Compatibility checks

- [x] 3.1 Add a fixed fixture from an independent implementation. Record the inputs, tool version and expected bytes. Verify both directions. Run zig fmt --check src, zig build and zig build test. Commit with this checkbox update.
