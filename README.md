
# Welcome to Hubert!

Hubert is a flexible tool to help you manage your APIs and ensure that your contracts are always up to date accross your services.


### Development setup

Build the project:

```bash
go build -o hubert cmd/cli/main.go
```

Run the CLI:

```bash
./hubert
``` 

Runnings tests:

```bash
go test ./...
```

Update dependencies:

```bash
go mod tidy
```

