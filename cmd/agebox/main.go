package main

import (
	"fmt"
	"os"

	"github.com/aham11/agebox/internal/contacts"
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
