# Tasks

## 1. Input and terminal

- [x] 1.1 Add file selection and source snapshots in src/files/transfer.zig. Test directories, symlinks, FIFOs and source replacement. Run zig build test and commit with this checkbox update.
- [x] 1.2 Add password entry in src/util/password.zig. Use a pseudo-terminal to check echo, confirmation, empty passwords, cancellation and terminal restoration. Run zig build test and commit with this checkbox update.

## 2. File transfer

- [x] 2.1 Add private temporary files, final source checks and exclusive publication. Test conflicts, write failures, sync errors, cancellation and cleanup. Run zig build test and commit with this checkbox update.
- [x] 2.2 Connect both codec operations to the transfer module. Verify the default .seal suffix and extensionless obfuscated names, destination conflicts in both modes, original basename recovery, empty files and multi-record files. Check that late authentication errors leave no published plaintext. Run zig build test and commit with this checkbox update.

## 3. Command interface

- [x] 3.1 Register both ZLI commands and add inline tests for help, the encryption-only -o flag, operand counts, output paths and exit status. Run zig build test and commit with this checkbox update.
- [x] 3.2 Exercise the executable in a temporary directory. Test a restore conflict and a round trip in a second directory. Check wrong passwords, trailing bytes and interruptions. Verify source contents after each case. Run zig fmt --check src, zig build and zig build test. Commit with this checkbox update.

## Verification results

Zig 0.17.1 on macOS passed formatting, the native build and all 16 tests.
A separate pseudo-terminal run checked 12 cases with the built executable.
The run used an 82176-byte input and a password with leading and trailing spaces.

- Default encryption created note.txt.seal. Obfuscation produced 32 lowercase hex digits without an extension.
- Decryption in a second directory restored note.txt byte for byte with mode 0600.
- Both destination conflicts kept the existing files.
- Empty input at the password prompt, a mismatch and two interrupts restored terminal echo. The interrupts occurred at the prompt and during transfer.
- A wrong password and a damaged final tag produced the same error. The reader also rejected a trailing byte.
- Each case preserved the source bytes. A separate run without a controlling terminal rejected redirected password input.
