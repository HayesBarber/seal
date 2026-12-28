# seal-filename-obfuscation Specification

## Purpose

Hide descriptive filenames during encryption and restore them in the current directory.

## Requirements

### Requirement: Optional rename
seal SHALL accept -o or --obfuscate on encrypt before or after the path and protect only the original basename inside the encrypted payload.

#### Scenario: seal encrypt notes.txt -o succeeds
- **WHEN** seal encrypt notes.txt -o succeeds
- **THEN** seal creates a separate output with 32 random lowercase hexadecimal characters without an extension and prints the new name for a single file

#### Scenario: the random name exists
- **WHEN** the random name exists
- **THEN** seal generates another name without replacing the existing entry

#### Scenario: an encrypted file receives -o on encryption
- **WHEN** an encrypted file receives -o on encryption
- **THEN** seal skips the file and preserves its name

### Requirement: Restoration
seal SHALL use verified filename metadata only within the current parent directory.

#### Scenario: a user moves an obfuscated file and decrypts it
- **WHEN** a user moves an obfuscated file and decrypts it
- **THEN** seal restores and prints the original basename in the new directory for a single file

#### Scenario: the original name already exists as another entry
- **WHEN** the original name already exists as another entry
- **THEN** seal leaves both entries intact and reports the path and conflict as a failure

#### Scenario: a user renames a file encrypted without obfuscation and decrypts it
- **WHEN** a user renames a file encrypted without obfuscation and decrypts it
- **THEN** seal removes one trailing .seal or appends .decrypted if absent

#### Scenario: the stored name contains a path separator or names a parent directory
- **WHEN** the stored name contains a path separator or names a parent directory
- **THEN** seal rejects the name before writing

### Requirement: Ordinary output names
seal SHALL append .seal to the complete plaintext basename unless -o applies. Verified stored names SHALL take precedence on decryption. Both commands SHALL fail on a fixed name conflict without replacing either entry, even with either -y or --yes.

#### Scenario: Repeated suffix
- **WHEN** a user encrypts plaintext archive.tar.gz.seal
- **THEN** seal creates archive.tar.gz.seal.seal and decryption removes only the last suffix

#### Scenario: Legacy input
- **WHEN** a user decrypts older unnamed ciphertext notes.txt
- **THEN** seal creates notes.txt.decrypted

#### Scenario: Existing destination
- **WHEN** notes.txt.seal exists during ordinary encryption of notes.txt
- **THEN** seal reports the conflict and preserves both files
