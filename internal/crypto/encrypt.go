package crypto

import (
	"fmt"
	"io"
	"os"

	"filippo.io/age"
)

func EncryptFile(inputPath, outputPath, publicKey string) error {
	recipient, err := age.ParseX25519Recipient(publicKey)
	if err != nil {
		return err
	}
	input, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("open input file:%w", err)
	}
	defer input.Close()

	output, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer output.Close()
	writer, err := age.Encrypt(output, recipient)
	if err != nil {
		return err
	}
	defer writer.Close()
	_, err = io.Copy(writer, input)
	return err
}
