# Spec Delta

## MODIFIED Requirements

### Requirement: Command grammar
seal SHALL accept exactly one path per operation with the following syntax.

```text
seal encrypt [-r|--recursive] [-o|--obfuscate] [--jobs N] [--no-progress] [-y|--yes] [--] <path>
seal decrypt [-r|--recursive] [--jobs N] [--no-progress] [-y|--yes] [--] <path>
```

#### Scenario: Select the operation
- **WHEN** the user runs `seal encrypt notes.txt` or `seal decrypt notes.txt`
- **THEN** seal selects the corresponding operation with all options off

#### Scenario: Use a literal path
- **WHEN** the user runs `seal encrypt -- -o`
- **THEN** seal treats `-o` as the path and leaves obfuscation off

#### Scenario: Invalid command or path count
- **WHEN** the user supplies an unknown command, omits a required path or supplies multiple paths
- **THEN** seal prints a reason and brief usage to stderr and exits nonzero before dispatch


## ADDED Requirements

### Requirement: Worker limit option
Both commands SHALL accept a positive decimal integer for `--jobs N` before or after the path. Help SHALL show the default of four and the memory cost of increased concurrency.

#### Scenario: Set the limit
- **WHEN** the user runs `seal encrypt -r --jobs 2 docs` or `seal decrypt -r docs --jobs 2`
- **THEN** seal limits concurrent transfers to two

#### Scenario: Invalid limit
- **WHEN** the value is missing, zero, negative, nonnumeric or exceeds the integer range
- **THEN** seal reports a usage error before prompting or writing files

#### Scenario: Single input
- **WHEN** the user selects one file with a valid limit
- **THEN** seal processes it once with single-file output
