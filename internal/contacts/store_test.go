package contacts

import (
	"path/filepath"
	"testing"
)

func TestStoreGet(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(t *testing.T, store Store)
		contact   string
		wantKey   string
		wantError bool
	}{
		{
			name: "returns contact public key",
			setup: func(t *testing.T, store Store) {
				if err := store.Add("bob", "age1test"); err != nil {
					t.Fatalf("Add() error = %v", err)
				}
			},
			contact: "bob",
			wantKey: "age1test",
		},
		{
			name:      "returns error when contact does not exist",
			setup:     func(t *testing.T, store Store) {},
			contact:   "unknown",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := Store{
				Path: filepath.Join(t.TempDir(), "contacts.json"),
			}

			tt.setup(t, store)

			got, err := store.Get(tt.contact)
			if tt.wantError {
				if err == nil {
					fatal(t, err, "error")
				}
				return
			}

			if err != nil {
				t.Fatalf("Get() error = %v", err)
			}

			if got != tt.wantKey {
				fatal(t, got, tt.wantKey)
			}
		})
	}
}

func fatal(t *testing.T, got any, want any) {
	t.Helper()
	t.Fatalf("got %v, want %v", got, want)
}
