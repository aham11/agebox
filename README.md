# AgeBox

AgeBox is a small Go CLI application for encrypting and decrypting files using AGE.

The project was built to practice Effective Go concepts such as package organization, error handling, interfaces, file I/O, JSON encoding/decoding, and testing.

## Features

- Store AGE public keys by contact name
- Encrypt files using a contact alias
- Decrypt files using an AGE identity
- JSON-based contact persistence
- Unit and integration tests

## Project Structure

```text
.
├── cmd/
│   └── agebox/
│       └── main.go
├── internal/
│   ├── contacts/
│   │   ├── store.go
│   │   └── store_test.go
│   └── crypto/
│       ├── encrypt.go
│       ├── decrypt.go
│       └── crypto_test.go
├── go.mod
├── go.sum
└── README.md
```
## Installation

```bash
git clone https://github.com/aham11/agebox.git
cd agebox

go test ./...
```
## Add a Contact

```bash
go run ./cmd/agebox add bob age1xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```
A `contacts.json file will be created automatically when the first contact is added.

## Encrypt a File

``bash
go run ./cmd/agebox encrypt secret.txt --to bob
```undefined

Output:
```
text
secret.txt.age
```undefined

## Decrypt a File
```
bash
go run ./cmd/agebox decrypt secret.txt.age --identity key.txt
```undefined

Output:
```
text
secret.txt.age.decrypted
```undefined

## Running Tests
```
bash
go test ./...
```undefined

## Effective Go Concepts Practiced

### Package Organization

The project separates CLI logic, contact management, and cryptographic operations into dedicated packages.

### Error Handling

Errors are wrapped with context using:
```
go
fmt.Errorf("open input file: %w", err)
```undefined

### Interfaces

`*os.File` implements both:
```
go
io.Reader
io.Writer
```undefined

which allows direct integration with:
```
go
json.NewDecoder(file)
json.NewEncoder(file)
`

### Streaming I/O

The project uses streaming APIs instead of loading entire files into memory whenever possible.

### Testing

The project includes:

- Table-driven tests
- Subtests with `t.Run`
- Temporary directories with `t.TempDir`
- End-to-end encryption/decryption workflow tests

## Future Improvements

- Multiple recipients
- Contact listing
- Contact removal
- Better CLI help output
- Structured logging

