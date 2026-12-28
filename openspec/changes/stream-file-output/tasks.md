# Tasks

## 1. File format

- [ ] 1.1 Add bounded header inspection and streaming age readers and writers in codec.go. Verify legacy fixtures, empty files, chunk boundaries and late corruption with Go tests. Commit the codec and this checkbox update.
- [ ] 1.2 Add destination selection for suffixes, legacy inputs and verified stored names. Test repeated suffixes, unsafe names and random collisions. Commit the naming rules and this checkbox update.

## 2. File processing

- [ ] 2.1 Replace direct writes in file.go with private temporary files and exclusive publication. Remove size checks. Replace overwrite tests. Verify both directions above 256 MiB, bounded buffer use, link skips, conflicts and injected I/O failures. Commit the change and this checkbox update.
- [ ] 2.2 Return source and output records to main.go. Exclude temporary files from traversal. Update stdout, summaries and help. Verify mixed trees, password reuse and single-file results with go test ./.... Commit the change and this checkbox update.

## 3. Consent and cancellation

- [ ] 3.1 Add the terminal prompt and both aliases (-y, --yes) to both commands. Test each alias before and after the path. Verify consent, refusal, EOF, changed files, removal failures and 98 successes with two conflicts in each direction. Run go test ./... and commit with this checkbox update.
- [ ] 3.2 Check cancellation during transfers, prompts and deletion. Verify temporary file removal, partial totals, spinner cleanup and exit 130 with each alias and without automatic consent. Run go test -race ./... on macOS and commit with this checkbox update.
