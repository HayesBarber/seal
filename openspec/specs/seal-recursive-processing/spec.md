# seal-recursive-processing Specification

## Purpose

Process one directory tree with a single password and report the outcome for the entire tree.

## Requirements

### Requirement: Explicit recursion
seal SHALL require -r or --recursive on directories for both commands and accept either flag on a single file.

#### Scenario: the path is . without the flag
- **WHEN** the path is . without the flag
- **THEN** seal reports a usage error before prompting

#### Scenario: the path is a file with -r
- **WHEN** the path is a file with -r
- **THEN** seal uses single-file output without a spinner

#### Scenario: the user selects a directory with --recursive
- **WHEN** the user selects a directory with --recursive
- **THEN** seal includes hidden files and subdirectories, including .git, without another confirmation

### Requirement: File selection
seal SHALL process each initial entry once, exclude new outputs and reserved .seal-tmp- names with 32 lowercase hexadecimal digits and apply the single-file skip rules throughout the tree.

#### Scenario: the tree contains links, files already in the requested state and eligible files
- **WHEN** the tree contains links, files already in the requested state and eligible files
- **THEN** seal skips symbolic links, files with multiple hard links and files in the requested state, reports each hard-link reason and processes the rest

#### Scenario: every entry qualifies for a routine skip
- **WHEN** every entry qualifies for a routine skip
- **THEN** seal reports the skip count without a password and exits 0

### Requirement: Password reuse
seal SHALL use one password for the tree and request confirmation once only for encryption.

#### Scenario: a password fails for one encrypted file
- **WHEN** a password fails for one encrypted file
- **THEN** seal preserves that file, reports its path and tries the next file with the same password

### Requirement: Failure handling
seal SHALL continue after individual errors and include failures in the final summary.

#### Scenario: a file exceeds the size limit, has detectable damage or has a name conflict
- **WHEN** a valid file exceeds the former size limit
- **THEN** seal processes it and continues with the next file

#### Scenario: Damage or conflict
- **WHEN** a file has detectable damage or has a name conflict
- **THEN** seal preserves that file, reports its path and reason, continues and returns nonzero

### Requirement: Terminal feedback
seal SHALL show only an unlabeled spinner for directory progress when stderr is a terminal and the user omits --no-progress.

#### Scenario: a prompt, diagnostic or summary appears
- **WHEN** a prompt, diagnostic or summary appears
- **THEN** seal clears the spinner before the message and omits individual rename results

#### Scenario: stderr goes to a log
- **WHEN** stderr goes to a log
- **THEN** the log contains no spinner frames

#### Scenario: A script records a pseudo-terminal
- **WHEN** a user runs either directory operation with --no-progress and stderr uses a pseudo-terminal
- **THEN** seal emits no spinner frames or spinner cleanup characters
- **AND** seal preserves password prompts, diagnostics, the final summary and the exit code

#### Scenario: The user interrupts a run without progress
- **WHEN** the user presses Ctrl+C during directory processing with --no-progress after password entry
- **THEN** seal prints partial totals on stderr and exits with code 130 without spinner output

### Requirement: Tree deletion
seal SHALL ask once after traversal for both commands if any file succeeded. With -y or --yes seal SHALL automatically delete only eligible sources after traversal.

#### Scenario: Partial success
- **WHEN** 98 files succeed and two fail and the user approves deletion
- **THEN** seal deletes the 98 unchanged successful sources, keeps the two failed sources and returns nonzero

#### Scenario: Automatic deletion
- **WHEN** the same run uses -y or --yes
- **THEN** seal applies the same selection without a deletion prompt

#### Scenario: No successes
- **WHEN** no file succeeds
- **THEN** seal omits the deletion prompt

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
