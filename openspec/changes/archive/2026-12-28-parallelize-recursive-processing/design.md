# Design

## Context

The directory walk calls process synchronously. The first password prompt also installs the interrupt context. Each successful publication appends to a shared deletion list.

## Goals / Non-Goals

**Goals:** Reduce elapsed time for trees of small files. Preserve independent recovery, exclusive publication and safe deletion.

**Non-Goals:** Change the file format, split individual files or add an archive mode.

## Decisions

### Use a fixed default of four

Three encryption runs per setting on the same 48 files gave these results. The benchmark included stream encryption and file sync. It excluded CLI prompts, publication and deletion.

| Workers | Median seconds | Maximum RSS (MiB) |
| --- | ---: | ---: |
| 1 | 21.56 | 775 |
| 2 | 11.23 | 1288 |
| 4 | 6.10 | 2059 |
| 8 | 4.37 | 4110 |

Four meets the approximate six-second goal. Eight doubles peak memory for a further 1.73 seconds of savings. Use the same default for decryption pending verification. Let users select a positive limit with --jobs. CPU count alone cannot predict memory use.

### Coordinate file operations

Keep WalkDir as the producer. It reads each directory before dispatching its entries. Acquire a slot before starting a goroutine. This bounds goroutines even for large limits. Copy the request per file and use a private result slice. Keep processFile and its exclusive rename checks. If two files target one name, only one can publish. Either can win.

Separate eligibility checks from transfer. Prepare the first eligible input on the traversal goroutine. Prompt once and install signal handling before dispatching that file. Close every prepared input on cancellation.

Use one coordinator for password input, spinner state, diagnostics, counters and deletion records. Pause the spinner for terminal messages. Pass the established context and read-only password to workers. Drain results while waiting for slots. Clear the password after all workers exit.

### Stop at publication boundaries

Stop dispatch on cancellation. Check cancellation before each publication attempt. Allow a rename in progress to finish. Collect every result before reporting totals or starting cleanup. Exclude cancelled transfers from failures. Count publication errors and retain completed outputs. Skip pending deletions after interruption.

## Risks / Trade-offs

- Go can retain memory after a transfer. Document --jobs 1 for limited memory.
- Completion order can vary. Use barriers in cancellation tests and check totals independently of diagnostic order.
- Shared test hooks can race. Protect concurrent hooks and run the race detector.

## CLI verification

The test Mac ran each command three times per limit. Each pair used a new copy of the same 48 OpenSpec files from main. The test supplied a disposable password through a terminal and used -ry --no-progress. Timing included startup, prompts, publication and deletion. All 24 commands reported 48 successes, 48 deletions, zero skips and zero failures. Each recovered tree matched all original paths and bytes.

| Jobs | Median encryption (s) | Median decryption (s) | Peak RSS for encryption (MiB) | Peak RSS for decryption (MiB) |
| --- | ---: | ---: | ---: | ---: |
| 1 | 22.462 | 22.305 | 777 | 522 |
| 2 | 11.971 | 11.581 | 1035 | 1290 |
| 4 | 5.983 | 6.057 | 2316 | 2316 |
| 8 | 5.968 | 4.533 | 4111 | 4369 |

Peak RSS is the highest resident memory measurement across three runs for each command and limit. Four jobs met the approximate six-second target for both operations. Eight jobs gave variable encryption times from 4.426 to 7.018 seconds. Keep four as the default for both commands.
