# seal-file-format Specification

## Purpose

Define the bytes that Seal writes and the checks that a reader must complete to recover a file.

## Requirements

### Requirement: Public header

The public header SHALL contain compact UTF-8 JSON and one final LF byte (4096 bytes maximum). Require each field once. Write in table order. Accept any order.

| Field | Value |
| --- | --- |
| format | String "SEAL" |
| version | Integer 1 |
| salt | 16 random batch bytes encoded with standard padded Base64 |
| nonce_prefix | 16 random per-file bytes encoded with standard padded Base64 |

Reject invalid fields, noncanonical Base64 and unknown versions before scrypt.

#### Scenario: Unknown version
- **WHEN** the version is 2
- **THEN** the reader rejects the header before running scrypt

### Requirement: Batch key

Seal SHALL use a cryptographic random source for each fresh batch salt and file prefix. Seal SHALL derive 32 bytes with scrypt from the exact password bytes and decoded salt (N = 262144, r = 8, p = 1). A batch SHALL derive once per distinct salt and discard its keys at completion.

#### Scenario: Two files share a batch
- **WHEN** Seal encrypts two files together
- **THEN** both headers contain the same salt and each file gets an independent prefix
- **AND** either file can be decrypted alone with the password

### Requirement: Authenticated records

Seal SHALL write the public header, a two-byte unsigned big-endian private metadata length, record 0 (private metadata) and data records starting at 1. Exclude the tag from the length. Each record SHALL contain XChaCha20-Poly1305 ciphertext followed by its 16-byte tag. Seal SHALL append the unsigned 64-bit big-endian record index to the decoded prefix to form the nonce. Each record SHALL use the exact public header bytes including LF followed by the two length bytes as associated data.

#### Scenario: Two data records change places
- **GIVEN** record 0 contains private metadata and records 1 and 2 each contain 65536 bytes of encrypted file data plus a tag
- **WHEN** someone swaps records 1 and 2 with their tags
- **THEN** the reader derives the nonce from the record's current position by appending index 1 to the file's nonce prefix
- **AND** authentication fails because Seal created the tag with the nonce for position 2
- **AND** the reader rejects the file before it releases any file data

### Requirement: Private metadata

Seal SHALL authenticate record zero before parsing it. Its plaintext SHALL be a UTF-8 JSON object with unique fields. Writers SHALL end the record at the closing brace. The private metadata length SHALL equal the JSON byte count and be in the range 1 through 4096. Writers SHALL reject larger metadata. Readers SHALL reject invalid lengths before allocation.

#### Scenario: Oversized record
- **WHEN** the private metadata length is 4097
- **THEN** the reader rejects the record before reading its payload

### Requirement: Private metadata fields

The required fields SHALL be filename (standard padded Base64 of the original basename bytes) and size (unsigned decimal integer in the u64 range, in plaintext bytes). Readers SHALL reject empty names, NUL, slash, dot and double dot after decoding. Readers SHALL ignore additional authenticated fields.

#### Scenario: Empty input
- **WHEN** size is zero
- **THEN** the file ends immediately after the private metadata tag

### Requirement: Exact stream length

Seal SHALL divide the contents into consecutive 65536-byte records. The last record SHALL contain only the remaining bytes, with no padding or empty terminator. Seal SHALL use bounded buffers and checked arithmetic. Writers SHALL fail if the input length differs from the declared size. Readers SHALL verify each tag before releasing that record and require exact end of input before reporting success. Seal SHALL reject any authentication failure, short read within a record or trailing byte.

#### Scenario: Exact boundary
- **WHEN** the source contains 65536 bytes
- **THEN** one data record occupies 65552 bytes including its tag

#### Scenario: Partial final record
- **WHEN** the source contains 65537 bytes
- **THEN** the second data record occupies 17 bytes including its tag

#### Scenario: Missing final record
- **WHEN** a file ends after a valid record but the authenticated size requires more data
- **THEN** the reader reports failure
