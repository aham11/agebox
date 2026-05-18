package crypto

import (
	"fmt"
	"io"
	"os"
	"strings"

	"filippo.io/age"
)

func parseIdentity(data []byte) (*age.X25519Identity, error) {
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "AGE-SECRET-KEY-") {
			return age.ParseX25519Identity(line)
		}
	}
	return nil, fmt.Errorf("identity file does not contain AGE-SECRET-KEY-")
}
func DecryptFile(inputPath, outputPath, identityPath string) error {
	identityData, err := os.ReadFile(identityPath)
	if err != nil {
		return fmt.Errorf("read identity file: %w", err)
	}
	identity, err := parseIdentity(identityData)
	if err != nil {
		return fmt.Errorf("parse identity: %w", err)
	}
	input, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("open imput file: %w", err)
	}
	defer input.Close()
	output, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("create output file :%w", err)
	}
	defer output.Close()
	reader, err := age.Decrypt(input, identity)
	if err != nil {
		return fmt.Errorf("decrypt file: %w", err)
	}
	_, err = io.Copy(output, reader)
	if err != nil {
		return fmt.Errorf("write decrypted file :%w", err)
	}
	return nil
}
