# Tasks

## 1. Foundation

- [x] 1.1 Add the encryption dependency and document the versioned format. Verify dependency resolution with go mod verify. Commit the verified work and checkbox.

## 2. Operation

- [x] 2.1 Implement authenticated encoding and decoding. Test empty and binary data, wrong passwords, malformed headers and altered payloads. Commit the verified work and checkbox.
- [x] 2.2 Implement selection and direct writes. Test links, state skips, file identity and both sides of the size limit. Record peak memory and document overwrite risks. Commit the verified work and checkbox.

## 3. Connect the CLI

- [ ] 3.1 Implement hidden password input. Test confirmation, empty input, missing terminals and echo restoration with a pseudo-terminal. Commit the verified work and checkbox.
- [ ] 3.2 Connect both commands and document single-file usage. Test round trips, delayed prompts, skips, size errors, stream selection and exit codes. Verify that pending features fail before a write. Commit the work and checkbox.
