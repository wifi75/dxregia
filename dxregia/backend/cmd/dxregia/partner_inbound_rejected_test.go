package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRejectedProvisioningDropsStoredPassword(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "local_data", "dxregia-partners")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	password := "0123456789abcdef0123456789abcdef0123456789abcdef"
	for call, result := range map[string]string{"F4REJ-2": "Account Mojo esistente da verificare", "F4OKK-2": "Abilitato in Mojo"} {
		if err := os.WriteFile(filepath.Join(dir, call+".inbound"), []byte(password), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, call+".result"), []byte(result), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	partners := map[string]partner{"F4REJ-2": {}, "F4OKK-2": {}}
	readProvisioningResults(root, filepath.Join(root, "partners.json"), partners)
	if readInboundPassword(root, "F4REJ-2") != "" {
		t.Fatal("la password rifiutata dal motore è rimasta salvata")
	}
	if readInboundPassword(root, "F4OKK-2") != password {
		t.Fatal("la password accettata dal motore è stata cancellata")
	}
}
