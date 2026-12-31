# Design

## Context

The Zig branch builds the root command. The codec will accept streams, a basename, a size and a batch context. The caller owns file publication.

## Goals / Non-Goals

**Goals:** Support independent decryption, bounded streaming and private filenames.

**Non-Goals:** Hide file length, restore permissions, read Go files or define command flags.

## Decisions

Use src/codec/format.zig for framing and src/codec/crypto.zig for Zig standard library calls. Keep tests in each module. Import the modules from the root test block.

Read the public header through LF with a bounded reader. Preserve the original bytes for authentication. Include the metadata length in the same authenticated data. This allows a sequential reader to locate the first data record without a seek.

Encode basename bytes in Base64 to preserve non-UTF-8 paths. Pad only metadata. The authenticated size determines the final record length. Even an empty file has a metadata tag.

For a 65537-byte file with 64 bytes of metadata, the layout is as follows. Offsets start immediately after LF.

| Offset | Bytes | Field |
| --- | ---: | --- |
| 0 | 2 | Length 00 40 in hex |
| 2 | 80 | Metadata and tag |
| 82 | 65552 | First data record and tag |
| 65634 | 17 | Last byte and tag |

The reader must reach EOF at offset 65651. An independent implementation will supply a fixed byte fixture before release.

## Risks / Trade-offs

- The public length reveals the exact content size. A one-byte file incurs one data byte and one tag after metadata.
- A batch salt links files. Generate a new salt for each encryption command. Discard the batch key after all tasks finish.
- One scrypt call uses about 256 MiB of working memory. Serialize derivations and reuse the result for each salt.
- A late error can leave verified bytes in the output stream. The caller must keep output private until the reader confirms EOF.
- Review the format and test vectors before writing user files. A future incompatible layout requires a new version.
