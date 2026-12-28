# Spec Delta

## MODIFIED Requirements

### Requirement: Integrity
seal SHALL write only authenticated plaintext chunks to private temporary storage and verify the complete payload before publication.

#### Scenario: the password is incorrect or authentication fails
- **WHEN** the password is incorrect or authentication fails
- **THEN** seal reports the path and “Incorrect password or damaged file.” and preserves the file

#### Scenario: either command detects a malformed seal header
- **WHEN** either command detects a malformed seal header
- **THEN** seal reports the damaged file as a failure and preserves it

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

## REMOVED Requirements

### Requirement: Direct overwrite
**Reason** An incomplete write can destroy the source.
**Migration** Use the separate output path.

### Requirement: Size limit
**Reason** Streaming bounds memory use.
**Migration** Check available disk space.

## ADDED Requirements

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
