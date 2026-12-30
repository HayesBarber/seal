# Spec Delta

## ADDED Requirements

### Requirement: Batch key reuse
Seal SHALL run scrypt once per encryption command with eligible files and once per distinct valid batch envelope during decryption. Seal SHALL use work factor 18.

#### Scenario: Workers start together
- **WHEN** four workers encrypt 55 files
- **THEN** all workers use the same protected batch key and perform one scrypt calculation in total

#### Scenario: Two commands use one password
- **WHEN** two commands encrypt files with the same password
- **THEN** each command generates a fresh batch key and salt

#### Scenario: A directory contains two batches
- **WHEN** Seal decrypts files from both batches with the correct password
- **THEN** Seal performs two scrypt calculations and authenticates each file independently

#### Scenario: All files are skipped
- **WHEN** Seal skips every file
- **THEN** Seal performs zero scrypt calculations
