# Spec Delta

## Purpose

Give macOS users a consistent terminal interface for file encryption and decryption.

## ADDED Requirements

### Requirement: Command syntax
seal SHALL accept exactly one path for encrypt or decrypt and show brief usage for invalid input.

#### Scenario: the user supplies zero or two paths
- **WHEN** the user supplies zero or two paths
- **THEN** seal exits with a usage error before any write

#### Scenario: the user requests -h or --help at either command or the root
- **WHEN** the user requests -h or --help at either command or the root
- **THEN** seal prints examples and the risk of data loss during an interrupted overwrite and exits 0

#### Scenario: the user passes -o or --obfuscate to decrypt
- **WHEN** the user passes -o or --obfuscate to decrypt
- **THEN** seal rejects the flag and explains that decrypt restores the original name automatically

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
seal SHALL send prompts, diagnostics and a one-line summary to stderr and reserve stdout for single-file rename results.

#### Scenario: one file qualifies for a routine skip
- **WHEN** one file qualifies for a routine skip
- **THEN** seal reports one skip and returns 0

#### Scenario: processing ends
- **WHEN** processing ends
- **THEN** seal reports the number encrypted or decrypted, skipped and failed and returns 0 only with zero failures

#### Scenario: a file fails
- **WHEN** a file fails
- **THEN** seal prints its path and reason separately and returns a nonzero code
