# Tasks

## 1. Command options and spinner control

- [x] 1.1 Bind --no-progress to both commands. Update help and use the empty spinner callback when selected. Test both flag positions, help, single files and spinner start and stop. Run `go test ./...`. Commit the changes with this checkbox update.

## 2. Directory output

- [ ] 2.1 Test encrypt and decrypt with a pseudo-terminal. Check default frames, suppression of frames and cleanup characters, prompts, errors, totals and exit codes. Check redirected stderr and Ctrl+C with partial totals and exit code 130. Run `go test -race ./...`. Commit the tests with this checkbox update.
