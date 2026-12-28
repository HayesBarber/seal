# Tasks

## 1. Prepare file operations

- [x] 1.1 Separate input selection from transfer. Test skips, password confirmation, prompt failure and descriptor cleanup. Run go test ./... and commit with this checkbox checked.
- [x] 1.2 Give each transfer private result storage. Centralize diagnostics, spinner control and cleanup records. Verify partial failures and deletion checks with go test ./... and commit with this checkbox checked.

## 2. Process directory entries concurrently

- [x] 2.1 Add bounded dispatch and result collection for both commands. Stop dispatch on cancellation and join all workers before cleanup. Adapt interruption tests with controlled publication barriers. Verify overlap, exclusive publication, totals and temporary file removal with go test -race ./... and commit with this checkbox checked.
- [x] 2.2 Connect --jobs to both commands and set the default to four. Update help and test invalid values, single files and limits of one and four. Run go test -race ./... and commit with this checkbox checked.

## 3. Verify recovery and performance

- [ ] 3.1 Test individual recovery after parallel encryption and concurrent decryption of existing files. Cover obfuscated names and mixed failures. Run go test -race ./... and commit with this checkbox checked.
- [ ] 3.2 Run both CLI operations three times per limit on disposable copies of the same 48 files. Compare 1, 2, 4 and 8 workers. Verify contents and totals. Record median times and peak memory in design.md. Investigate any large deviation from the six-second encryption target. Commit the results with this checkbox checked.
