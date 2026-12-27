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
