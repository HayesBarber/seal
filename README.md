# seal

## Build on macOS

Install Go 1.27.5. Connect to the internet to download the Go modules.
Run these commands in the project root.

```sh
go mod verify
go build -o seal .
./seal --help
```
