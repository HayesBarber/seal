# Design

## Context

The Zig branch builds the root command. The codec will accept streams, a basename, a size and a batch context. The caller owns file publication.

## Goals / Non-Goals

**Goals:** Support independent decryption, bounded streaming and private filenames.

**Non-Goals:** Restore permissions or define command flags.

## Decisions

Use src/codec/format.zig for framing and src/codec/crypto.zig for Zig standard library calls. Keep tests in each module. Import the modules from the root test block.

Read the public header through LF with a bounded reader. Preserve the original bytes for authentication. Include the private metadata length in the same authenticated data. This allows a sequential reader to locate the first data record without a seek.

Encode basename bytes in Base64 to preserve non-UTF-8 paths. The authenticated size determines the final record length. Even an empty file has a private metadata tag.

## File layout

The public header contains the public metadata. The next two bytes give the length of the private metadata. Seal encrypts the private metadata in record 0. It contains the original filename and file size.

Read from top to bottom. Each tag occupies 16 bytes.

```text
┌──────────────────────────────────────────────┐
│ Public JSON header + LF          ≤ 4096 bytes│
│ format, version, salt, nonce_prefix          │
├──────────────────────────────────────────────┤
│ Private metadata length               2 bytes│
├──────────────────────────────────────────────┤
│ Record 0 · Private metadata      1–4096 bytes│
│ Authentication tag                   16 bytes│
├──────────────────────────────────────────────┤
│ Record 1 · Encrypted data       1–65536 bytes│
│ Authentication tag                   16 bytes│
├──────────────────────────────────────────────┤
│ Repeat data and tag for each remaining chunk │
└──────────────────────────────────────────────┘
```

An empty file ends after the private metadata tag. Each full data record contains 65536 ciphertext bytes before its tag.

The two-byte unsigned field can represent values up to 65535. Version 1 limits private metadata to 4096 bytes. The reader excludes the tag from this count.

## Example

For a 65537-byte file with private metadata `{"filename":"YQ==","size":65537}` (32 bytes), the layout is as follows. Offsets start immediately after LF.

| Offset | Bytes | Field |
| --- | ---: | --- |
| 0 | 2 | Length 00 20 in hex |
| 2 | 48 | Private metadata and tag |
| 50 | 65552 | First data record and tag |
| 65602 | 17 | Last byte and tag |

The reader must reach EOF at offset 65619. An independent implementation will supply a fixed byte fixture before release.

## Risks / Trade-offs

- A batch salt links files. Generate a new salt for each encryption command. Discard the batch key after all tasks finish.
- One scrypt call uses about 256 MiB of working memory. Serialize derivations and reuse the result for each salt.
- A late error can leave verified bytes in the output stream. The caller must keep output private until the reader confirms EOF.
- Review the format and test vectors before writing user files. A future incompatible layout requires a new version.
