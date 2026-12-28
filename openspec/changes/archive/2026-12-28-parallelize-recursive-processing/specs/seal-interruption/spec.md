# Spec Delta

## MODIFIED Requirements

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
