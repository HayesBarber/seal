# Spec Delta

## MODIFIED Requirements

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
