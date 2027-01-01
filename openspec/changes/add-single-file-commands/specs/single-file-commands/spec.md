# Spec Delta

## Purpose

Define how Seal encrypts or decrypts a single local file and preserves its source and existing destinations.

## ADDED Requirements

### Requirement: Single input

Seal SHALL accept exactly one regular file for each command. Root help SHALL list encrypt and decrypt. Seal SHALL reject missing or extra operands, directories, final symlinks and special files before it prompts for a password or creates output.

#### Scenario: Directory input
- **WHEN** a user runs `seal encrypt .`
- **THEN** Seal reports the error on stderr and exits with a nonzero status before the password prompt

### Requirement: Terminal password entry

Seal SHALL read a nonempty password from the controlling terminal with echo off. Encryption SHALL require a matching second entry. Decryption SHALL prompt once. Seal SHALL preserve spaces, omit the line ending and restore terminal settings on success, error or handled interruption.

#### Scenario: Confirmation differs
- **WHEN** the second password differs from the first
- **THEN** Seal restores echo and exits with a nonzero status before it writes output

#### Scenario: No controlling terminal
- **WHEN** Seal cannot open the controlling terminal
- **THEN** Seal fails without reading a password from redirected stdin

### Requirement: Encrypt one file

Seal SHALL write a version 1 file in the source directory. By default, Seal SHALL append `.seal` to the full basename. With `-o`, Seal SHALL use a random filename without an extension. It SHALL store the original basename bytes and plaintext byte count in private metadata. Seal SHALL keep the source at its original path on success and failure.

#### Scenario: Preserve the original extension
- **WHEN** a user runs `seal encrypt notes.txt` and notes.txt.seal is available
- **THEN** Seal creates notes.txt.seal and keeps notes.txt

#### Scenario: Obfuscate the basename
- **WHEN** a user runs `seal encrypt -o notes.txt`
- **THEN** Seal creates a file whose entire name consists of 32 random lowercase hexadecimal digits
- **AND** the private metadata contains the original basename notes.txt

#### Scenario: Default output exists
- **WHEN** a user runs `seal encrypt notes.txt` and notes.txt.seal exists
- **THEN** Seal reports a conflict and leaves both files in place without creating another copy

#### Scenario: Empty file
- **WHEN** a user encrypts an empty file
- **THEN** the encrypted file ends after the private metadata tag
- **AND** the original empty file remains in place

### Requirement: Decrypt one file

Seal SHALL accept encrypted files with or without an extension. Seal SHALL restore the authenticated basename in the input directory. It SHALL verify the entire stream and exact EOF before publishing plaintext. It SHALL retain the encrypted source in all cases.

#### Scenario: Restore in a different directory
- **WHEN** a user moves the encrypted copy of notes.txt to an empty directory and decrypts it
- **THEN** Seal creates notes.txt there with the original bytes and keeps the encrypted copy

#### Scenario: Invalid final record
- **WHEN** the last authentication tag fails after earlier records passed
- **THEN** Seal discards temporary plaintext and leaves the encrypted file in place

### Requirement: Exclusive output

Seal SHALL use a private temporary file in the same directory and publish the complete output without replacing any existing entry. Seal SHALL stop if it detects a source change before publication. On failure or handled cancellation before publication, Seal SHALL remove its temporary file and retain the source. If cleanup fails, Seal SHALL report the remaining path.

#### Scenario: Original still exists
- **WHEN** the original basename already exists at publication
- **THEN** decryption fails and both existing files retain their contents

#### Scenario: Interrupt during transfer
- **WHEN** Seal handles an interrupt before publication
- **THEN** Seal stops without publishing a partial file and keeps the source

### Requirement: Command results

Seal SHALL print the output path on stdout after successful publication and exit with status zero. Seal SHALL send prompts and errors to stderr or the controlling terminal. Failures SHALL return a nonzero status. Seal SHALL omit passwords and key material from all messages.

#### Scenario: Authentication failure
- **WHEN** the password is wrong or an authentication tag is invalid
- **THEN** Seal gives the same diagnostic for both cases and prints no success path
