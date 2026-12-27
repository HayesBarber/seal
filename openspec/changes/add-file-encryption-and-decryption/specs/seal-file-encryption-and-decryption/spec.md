# Spec Delta

## Purpose

Protect the contents of a regular file and restore the exact original bytes with the password.

## ADDED Requirements

### Requirement: Direct overwrite
seal SHALL prepare the complete result in memory and overwrite the same file without a temporary file or journal.

#### Scenario: a user encrypts file.txt
- **WHEN** a user encrypts file.txt
- **THEN** the file keeps its identity and name and contains authenticated ciphertext

#### Scenario: a user decrypts a valid file with the correct password
- **WHEN** a user decrypts a valid file with the correct password
- **THEN** the file contains the exact original bytes, including a length of zero for an empty input

### Requirement: Size limit
seal SHALL limit the original data to 256 MiB and exclude format overhead.

#### Scenario: the original contains 268435456 bytes
- **WHEN** the original contains 268435456 bytes
- **THEN** both operations accept the size

#### Scenario: the original exceeds the limit
- **WHEN** the original exceeds the limit
- **THEN** seal reports the path and size as a failure before writing

### Requirement: Integrity
seal SHALL verify the complete encrypted payload before decryption writes any data.

#### Scenario: the password is incorrect or authentication fails
- **WHEN** the password is incorrect or authentication fails
- **THEN** seal reports the path and “Incorrect password or damaged file.” and preserves the file

#### Scenario: either command detects a malformed seal header
- **WHEN** either command detects a malformed seal header
- **THEN** seal reports the damaged file as a failure and preserves it

### Requirement: Safe selection
seal SHALL skip symbolic links and regular files with multiple hard links before reading data.

#### Scenario: either command receives a symbolic link
- **WHEN** either command receives a symbolic link
- **THEN** seal counts one skip and leaves the target intact

#### Scenario: the link count exceeds one
- **WHEN** the link count exceeds one
- **THEN** seal counts one skip and reports the path and reason

### Requirement: State detection
seal SHALL skip recognized well-formed encrypted input on encryption and ordinary plaintext on decryption.

#### Scenario: a user encrypts an already encrypted file
- **WHEN** a user encrypts an already encrypted file
- **THEN** seal counts one skip without a password or integrity check

#### Scenario: a user decrypts ordinary plaintext
- **WHEN** a user decrypts ordinary plaintext
- **THEN** seal counts one skip and preserves the bytes
