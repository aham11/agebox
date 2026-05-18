package main

import (
	"fmt"
	"os"

	"github.com/aham11/agebox/internal/contacts"
	"github.com/aham11/agebox/internal/crypto"
)

func run(args []string) error {
	store := contacts.Store{
		Path: "contacts.json",
	}
	if len(args) < 2 {
		return fmt.Errorf("usage:agebox <command>")
	}
	switch args[1] {
	case "add":
		if len(args) != 4 {
			return fmt.Errorf("usage:agebox add <name> <public-key>")
		}
		return store.Add(args[2], args[3])
	case "get":
		if len(args) != 3 {
			return fmt.Errorf("usage:agebox get <name>")
		}
		key, err := store.Get(args[2])
		if err != nil {
			return err
		}
		fmt.Println(key)
		return nil
	case "encrypt":
		if len(args) != 5 {
			return fmt.Errorf("usage:agebox encrypt <file> --to <name>")
		}
		if args[3] != "--to" {
			return fmt.Errorf("missing --to flag")
		}
		publicKey, err := store.Get(args[4])
		if err != nil {
			return err
		}
		inputPath := args[2]
		outputPath := inputPath + ".age"
		fmt.Println("writing encrypted file:", outputPath)
		return crypto.EncryptFile(inputPath, outputPath, publicKey)
	case "decrypt":
		if len(args) != 5 {
			return fmt.Errorf("error: agebox decrypt <file.age> --identity <key.txt>")
		}
		if args[3] != "--identity" {
			return fmt.Errorf("missing --identity flag")
		}
		inputPath := args[2]
		outputPath := inputPath + ".decrypted"
		identityPath := args[4]
		fmt.Println("writing decrypted file:", outputPath)
		return crypto.DecryptFile(inputPath, outputPath, identityPath)
	default:
		return fmt.Errorf("unkown command: %s", args[1])
	}
}

func main() {
	if err := run(os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
