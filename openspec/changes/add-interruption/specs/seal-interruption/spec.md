# Spec Delta

## Purpose

Stop a command at a file boundary and tell the user which operations finished.

## ADDED Requirements

### Requirement: Controlled stop
seal SHALL stop scheduling files on Ctrl+C and exit with code 130 after the active write and associated rename finish.

#### Scenario: Ctrl+C occurs during a password prompt
- **WHEN** Ctrl+C occurs during a password prompt
- **THEN** seal restores terminal echo and exits without writing

#### Scenario: Ctrl+C occurs before the first write to the current file
- **WHEN** Ctrl+C occurs before the first write to the current file
- **THEN** seal leaves that file untouched and starts no further files

#### Scenario: Ctrl+C occurs during a single-file overwrite with a pending rename
- **WHEN** Ctrl+C occurs during a single-file overwrite with a pending rename
- **THEN** seal completes the write and rename and prints the resulting name before exit

### Requirement: Partial totals
seal SHALL clear the recursive spinner and print an interrupted summary on stderr.

#### Scenario: Ctrl+C occurs during the second successful write in a tree of four eligible files
- **WHEN** Ctrl+C occurs during the second successful write in a tree of four eligible files
- **THEN** seal counts two successes and excludes the two unvisited files

#### Scenario: a pending rename fails during interruption
- **WHEN** a pending rename fails during interruption
- **THEN** seal reports the path and counts the failure before exit 130
