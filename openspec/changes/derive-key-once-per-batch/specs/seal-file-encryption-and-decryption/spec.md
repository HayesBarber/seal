# Spec Delta

## ADDED Requirements

### Requirement: Independent file access
Seal SHALL give each file a fresh age file key and include the password-protected batch key in each new file header.

#### Scenario: A user moves one file
- **WHEN** the user decrypts that file alone with the correct password in a new process
- **THEN** Seal restores the original bytes and any protected basename without external key material

#### Scenario: The input has an unsupported format marker or invalid header length
- **WHEN** either command reads that input
- **THEN** Seal reports failure, preserves the source and publishes no output
