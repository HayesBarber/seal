# Spec Delta

## ADDED Requirements

### Requirement: Concurrent file processing
For recursive encryption and decryption, seal SHALL process eligible files concurrently up to the specified limit. The default SHALL be four. Each encrypted file SHALL support individual decryption with the tree password.

#### Scenario: Default limit
- **WHEN** five eligible files are ready and the first four transfers remain active
- **THEN** seal waits for a transfer to finish before starting the fifth

#### Scenario: Sequential operation
- **WHEN** the user specifies `--jobs 1`
- **THEN** seal completes each file before starting the next in traversal order

#### Scenario: Independent recovery
- **WHEN** the user moves one encrypted output to an empty directory and decrypts it with the password
- **THEN** seal restores its contents without other files from the tree

#### Scenario: Concurrent completion
- **WHEN** two transfers succeed and one fails in a different order from traversal
- **THEN** seal reports two successes and one failure and considers only the two successful sources for deletion
