# Tasks

## 1. File format

- [ ] 1.1 Implement version 2 envelope framing and streaming in codec.go. Verify size calculations, isolated recovery, obfuscated names, malformed lengths, version rejection and tamper detection with Go tests. Commit the changes with this checkbox.

## 2. Command state

- [ ] 2.1 Pass command state through main.go and file.go. Share encryption setup and cache decryption results by envelope. Verify derivation counts for skipped files, single files, concurrent trees and mixed batches. Run go test -race ./... and verify error cleanup and interruption. Commit the changes with this checkbox.

## 3. Performance and upgrade

- [ ] 3.1 Update worker memory guidance and its help test. Document the upgrade procedure. Compare three runs per version on copies of the same 55 files with four workers. Record elapsed times and verify byte equality after decryption. Run go test ./... and commit the results with this checkbox.
