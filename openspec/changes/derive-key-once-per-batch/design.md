# Design

## Context

main.go shares the password across workers. codec.go creates a new scrypt recipient for each transfer. Header inspection also uses the age header length to calculate the plaintext size.

## Goals / Non-Goals

Keep independent file access, streaming, filename restoration and safe publication. Exclude support for the previous format and data migration.

## Decisions

- Create command state after argument processing. Use sync.OnceValues on first transfer to generate an age X25519 identity. Encrypt its text once with age and scrypt at factor 18. Close the writer before workers use the envelope. Share setup errors across workers.
- Write SEAL, the format marker 0x02, a big-endian uint16 envelope length, the complete encrypted identity and an age X25519 payload. Limit the envelope to 4096 bytes before allocation. Keep the existing basename and content layout. Let age generate each file key.
- Read exactly the declared envelope bytes. Validate the scrypt stanza and factor before derivation. Authenticate the complete identity and reject trailing data. Parse the payload header separately for size checks. Reject unknown SEAL versions before output creation.
- Cache identity results by exact envelope bytes for one command. Synchronize initialization per entry. Limit concurrent derivations with a single permit to control memory use. Release references after workers finish. Authenticate every payload before publication.
- A separate key file would make recovery depend on another file. Lowering the work factor would reduce the cost of password guesses.

## Risks / Trade-offs

Each envelope adds several hundred bytes and identifies files from one batch. Disclosure of the identity exposes the batch. Limit its lifetime to one command. Cache memory grows with the number of distinct envelopes. Mixed batches can require more time.

The marker 0x02 identifies the header layout independently of the Seal release number. Only an earlier build can open files with the previous layout.
