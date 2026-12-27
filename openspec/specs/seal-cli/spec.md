# seal-cli Specification

## Purpose

Define the macOS source build and the command syntax for all seal operations.

## Requirements

### Requirement: Source build
The project SHALL provide a Go module and a root executable package that builds on macOS.

#### Scenario: Build from a fresh clone
- **WHEN** a user runs `go build -o seal .` at the repository root with the documented Go version
- **THEN** `./seal --help` lists encrypt and decrypt and returns 0

### Requirement: Command grammar
seal SHALL accept exactly one path per operation with the following syntax.

```text
seal encrypt [-r|--recursive] [-o|--obfuscate] [--] <path>
seal decrypt [-r|--recursive] [--] <path>
```

#### Scenario: Select the operation
- **WHEN** the user runs `seal encrypt notes.txt` or `seal decrypt notes.txt`
- **THEN** seal selects the corresponding operation with both options off

#### Scenario: Use a literal path
- **WHEN** the user runs `seal encrypt -- -o`
- **THEN** seal treats `-o` as the path and leaves obfuscation off

#### Scenario: Invalid command or path count
- **WHEN** the user supplies an unknown command, omits a required path or supplies multiple paths
- **THEN** seal prints a reason and brief usage to stderr and exits nonzero before dispatch

### Requirement: Operation flags
seal SHALL accept boolean flags before or after the path. Both commands SHALL accept -r and --recursive. Only encrypt SHALL accept -o and --obfuscate.

#### Scenario: Combine options
- **WHEN** the user runs `seal encrypt -r docs -o` or `seal encrypt --obfuscate docs --recursive`
- **THEN** both invocations select encryption of docs with recursion and filename obfuscation enabled

#### Scenario: Recursive decryption
- **WHEN** the user runs `seal decrypt -r .` or `seal decrypt . --recursive`
- **THEN** both invocations select recursive decryption of the current directory

#### Scenario: Invalid option for decryption
- **WHEN** the user passes -o or --obfuscate to decrypt
- **THEN** seal reports a usage error on stderr and explains that decryption restores the original filename automatically

#### Scenario: Unknown flag
- **WHEN** either command receives an unknown flag before the option terminator
- **THEN** seal exits nonzero with a usage error before it accesses the path

### Requirement: Command help
seal SHALL show brief root help with no arguments and full help for -h or --help at the root and each subcommand.

#### Scenario: Discover commands
- **WHEN** the user runs seal without arguments
- **THEN** seal lists both operations and the help option

#### Scenario: Read command help
- **WHEN** the user requests help
- **THEN** seal prints usage, applicable flags, examples and a warning about possible data loss during direct writes to stdout and exits 0 without a password
