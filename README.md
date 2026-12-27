# seal

## File format v1

The file starts with the five bytes `SEAL\x01`. One age v1 message follows.
It has one scrypt recipient with work factor 18.
The encrypted data starts with a two-byte unsigned big-endian metadata length.
Version 1 requires zero. The original bytes follow. The maximum is 256 MiB.

Make a backup before use. seal writes directly to the same file.
An interruption or write error can cause permanent data loss.
Do not change the file during processing. A skip does not verify integrity.
The selection and size tests on macOS arm64 used a maximum resident set of
1,083,604,992 bytes for a 256 MiB round trip and link checks.

## Use on macOS

Run `go build -o seal .`. Use a terminal for password input.

1. Run `./seal encrypt notes.txt`. Enter the same nonempty password twice.
2. Run `./seal decrypt notes.txt`. Enter the password once.

seal keeps the filename. It skips symbolic links and files with multiple
hard links. It skips files already in the requested state without a prompt.
The prefix `SEAL` is reserved. A malformed header causes an error.
Directory processing and filename obfuscation are unavailable.
seal sends prompts and results to standard error. Exit code 0 indicates
success or a skip. Exit code 1 indicates failure.
