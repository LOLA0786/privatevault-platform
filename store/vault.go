package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const baseDir = "data"

func EnsureOrgVault(orgID string) (string, error) {

	path := filepath.Join(baseDir, orgID, "receipts")

	err := os.MkdirAll(path, 0700)
	if err != nil {
		return "", err
	}

	return path, nil
}

func StoreReceipt(orgID, receiptID string, receipt any) error {

	dir, err := EnsureOrgVault(orgID)
	if err != nil {
		return err
	}

	file := filepath.Join(dir, fmt.Sprintf("%s.enc", receiptID))

	raw, err := json.Marshal(receipt)
	if err != nil {
		return err
	}

	encrypted, err := Encrypt(raw)
	if err != nil {
		return err
	}

	return os.WriteFile(file, encrypted, 0600)
}

func LoadReceipt(orgID, receiptID string) ([]byte, error) {

	file := filepath.Join(
		baseDir,
		orgID,
		"receipts",
		fmt.Sprintf("%s.enc", receiptID),
	)

	encrypted, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	return Decrypt(encrypted)
}
