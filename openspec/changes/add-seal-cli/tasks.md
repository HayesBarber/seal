# Tasks

## 1. Initialize the project

- [x] 1.1 Create the Go module, root main package and Cobra root command. Document the macOS prerequisites and source build. Run go mod verify and go build -o seal . and check ./seal --help. Commit the verified work and checkbox.

## 2. Define the command interface

- [x] 2.1 Register encrypt and decrypt with exactly one path. Test missing paths, extra paths, unknown commands and literal paths after --. Run go test ./... and commit the work and checkbox.
- [ ] 2.2 Register -r and --recursive on both commands and -o and --obfuscate only on encrypt. Test both flag positions, combined options and the decrypt diagnostic. Run go test ./... and commit the work and checkbox.
- [ ] 2.3 Add help examples and the direct write warning. Test root and subcommand help on both streams. Verify that unavailable operations exit nonzero without prompts or file changes. Commit the work and checkbox.
