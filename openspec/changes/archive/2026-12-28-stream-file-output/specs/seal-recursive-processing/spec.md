# Spec Delta

## MODIFIED Requirements

### Requirement: File selection
seal SHALL process each initial entry once, exclude new outputs and reserved .seal-tmp- names with 32 lowercase hexadecimal digits and apply the single-file skip rules throughout the tree.

#### Scenario: the tree contains links, files already in the requested state and eligible files
- **WHEN** the tree contains links, files already in the requested state and eligible files
- **THEN** seal skips symbolic links, files with multiple hard links and files in the requested state, reports each hard-link reason and processes the rest

#### Scenario: every entry qualifies for a routine skip
- **WHEN** every entry qualifies for a routine skip
- **THEN** seal reports the skip count without a password and exits 0

### Requirement: Failure handling
seal SHALL continue after individual errors and include failures in the final summary.

#### Scenario: a file exceeds the size limit, has detectable damage or has a name conflict
- **WHEN** a valid file exceeds the former size limit
- **THEN** seal processes it and continues with the next file

#### Scenario: Damage or conflict
- **WHEN** a file has detectable damage or has a name conflict
- **THEN** seal preserves that file, reports its path and reason, continues and returns nonzero

## ADDED Requirements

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
