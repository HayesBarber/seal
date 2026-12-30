# Tasks

## 1. File format

- [x] 1.1 Implement batch envelope framing and streaming in codec.go. Verify size calculations, obfuscated names, malformed lengths and tamper detection with Go tests. Commit the changes with this checkbox.

## 2. Command state

- [x] 2.1 Pass command state through main.go and file.go. Share encryption setup and cache decryption results by envelope. Verify derivation counts for skipped files, single files, concurrent trees and mixed batches. Run go test -race ./... and verify error cleanup and interruption. Commit the changes with this checkbox.

## 3. Performance

- [x] 3.1 Update worker memory guidance and its help test. Compare three runs per build on copies of the same 55 files with four workers. Record elapsed times and verify byte equality after decryption. Run go test ./... and commit the results with this checkbox.

### Local measurements

Each run used four workers, automatic password input and a fresh copy of the 55 openspec files from 938c225. The timer included terminal setup. After each run, all 55 decrypted paths and file contents matched the input.

| Build | Encryption (seconds) | Decryption (seconds) |
| --- | --- | --- |
| 9ecccca | 7.702, 6.917, 6.913 | 6.931, 6.914, 6.958 |
| 34621b5 | 1.274, 0.861, 0.880 | 0.852, 0.889, 0.857 |
