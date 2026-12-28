# seal-file-encryption-and-decryption Specification

## Purpose

Protect the contents of a regular file and restore the exact original bytes with the password.

## Requirements

### Requirement: Integrity
seal SHALL write only authenticated plaintext chunks to private temporary storage and verify the complete payload before publication.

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

### Requirement: Hidden input
seal SHALL request a nonempty password without echo only at the first eligible file.

#### Scenario: encryption starts
- **WHEN** encryption starts
- **THEN** seal requests the password twice and accepts matching nonempty entries of any length

#### Scenario: the entries differ or an entry is empty
- **WHEN** the entries differ or an entry is empty
- **THEN** seal exits immediately with an error and leaves all files intact

#### Scenario: decryption starts
- **WHEN** decryption starts
- **THEN** seal requests one password without confirmation

#### Scenario: a password is necessary without a terminal
- **WHEN** a password is necessary without a terminal
- **THEN** seal fails before writing

#### Scenario: all files qualify for routine skips
- **WHEN** all files qualify for routine skips
- **THEN** seal omits the password prompt

### Requirement: Results
seal SHALL send prompts, diagnostics and a one-line summary to stderr and reserve stdout for the final output name for each successful single-file command.

#### Scenario: one file qualifies for a routine skip
- **WHEN** one file qualifies for a routine skip
- **THEN** seal reports one skip and returns 0

#### Scenario: processing ends
- **WHEN** processing ends
- **THEN** seal reports the number encrypted or decrypted, skipped and failed and returns 0 only with zero failures

#### Scenario: a file fails
- **WHEN** a file fails
- **THEN** seal prints its path and reason separately and returns a nonzero code

### Requirement: Separate output
seal SHALL stream both operations with bounded file buffers and no fixed size limit. Seal SHALL use a private temporary file in the same directory and publish it exclusively after successful completion, sync and close.

#### Scenario: Large round trip
- **WHEN** a user encrypts and decrypts 268435457 bytes with the source moved aside
- **THEN** the separate result contains the exact original bytes

#### Scenario: Empty input
- **WHEN** a user decrypts an encrypted empty file
- **THEN** the output has zero bytes

#### Scenario: Late failure
- **WHEN** authentication, writing, sync or close fails before publication
- **THEN** seal removes the temporary file, reports the failure and keeps the source without publishing a result

### Requirement: Source deletion
seal SHALL ask once after processing if successful outputs exist, unless -y or --yes gives consent. Both commands SHALL restrict deletion to successful sources and check identity, size and modification time immediately before each deletion.

#### Scenario: Default answer
- **WHEN** the user presses Enter or declines
- **THEN** seal keeps both copies

#### Scenario: Consent
- **WHEN** the user confirms or supplies -y or --yes
- **THEN** seal deletes each eligible unchanged source after processing

#### Scenario: Changed source
- **WHEN** the path identifies another file or the size or modification time changed
- **THEN** seal keeps the entry, reports failure and continues

#### Scenario: Removal error
- **WHEN** deletion fails
- **THEN** seal reports the path and reason, retains the output and returns nonzero
