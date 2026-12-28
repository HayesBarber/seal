# seal-interruption Specification

## Purpose

Stop a command at a file boundary and tell the user which operations finished.

## Requirements

### Requirement: Controlled stop
After password entry, seal SHALL stop on Ctrl+C, cancel pending deletions even with either -y or --yes and exit 130. Seal SHALL keep completed outputs.

#### Scenario: Ctrl+C occurs during a password prompt
- **WHEN** Ctrl+C occurs during a password prompt
- **THEN** the default signal action terminates seal before any write

#### Scenario: Ctrl+C occurs before the first write to the current file
- **WHEN** Ctrl+C occurs before the first write to the current file
- **THEN** seal leaves that file untouched and starts no further files

#### Scenario: Ctrl+C occurs during a single-file overwrite with a pending rename
- **WHEN** either command receives Ctrl+C before publication
- **THEN** seal removes the active temporary file and keeps all sources

#### Scenario: Ctrl+C during confirmation
- **WHEN** the user interrupts the deletion prompt
- **THEN** seal keeps every source

#### Scenario: Ctrl+C during deletion
- **WHEN** one deletion has finished and the user interrupts cleanup
- **THEN** seal stops further deletions and reports the completed deletion

### Requirement: Partial totals
seal SHALL clear the spinner and report partial totals on stderr after interruption following password entry.

#### Scenario: Ctrl+C occurs during the second successful write in a tree of four eligible files
- **WHEN** one output is complete and the user interrupts the second transfer with all other files pending before publication with either -y or --yes
- **THEN** seal counts one completed output and zero deletions and excludes unvisited files

#### Scenario: a pending rename fails during interruption
- **WHEN** publication fails during cancellation
- **THEN** seal counts the failure, keeps all sources and exits 130

#### Scenario: Several transfers are active
- **WHEN** two outputs are complete and Ctrl+C cancels three transfers before publication with --yes
- **THEN** seal removes all three temporary files, reports two successes and zero deletions, and exits 130
