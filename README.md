# seal

## File format v1

The file starts with the five bytes `SEAL\x01`. One age v1 message follows.
It has one scrypt recipient with work factor 18.
The encrypted data starts with a two-byte unsigned big-endian metadata length.
Version 1 requires zero. The original bytes follow. The maximum is 256 MiB.
