package crypto

import (
	"os"
	"path/filepath"
	"testing"

	"filippo.io/age"
)

func TestEncryptAndDecryptFile(t *testing.T) {
	dir := t.TempDir()

	inputPath := filepath.Join(dir, "secret.txt")
	encryptedPath := filepath.Join(dir, "secret.txt.age")
	decryptedPath := filepath.Join(dir, "secret.txt.out")
	identityPath := filepath.Join(dir, "key.txt")

	secret := "secret message for malik"

	err := os.WriteFile(inputPath, []byte(secret), 0644)
	if err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatalf("GenerateX25519Identity() error = %v", err)
	}

	key := identity.String()

	err = os.WriteFile(identityPath, []byte(key), 0644)
	if err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	err = EncryptFile(
		inputPath,
		encryptedPath,
		identity.Recipient().String(),
	)
	if err != nil {
		t.Fatalf("EncryptFile() error = %v", err)
	}

	err = DecryptFile(
		encryptedPath,
		decryptedPath,
		identityPath,
	)
	if err != nil {
		t.Fatalf("DecryptFile() error = %v", err)
	}

	got, err := os.ReadFile(decryptedPath)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	if string(got) != secret {
		fatal(t, string(got), secret)
	}
}

func fatal(t *testing.T, got any, want any) {
	t.Helper()
	t.Fatalf("got %v, want %v", got, want)
}
