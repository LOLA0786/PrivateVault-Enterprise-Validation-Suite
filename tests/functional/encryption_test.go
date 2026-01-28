package functional

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestEncryptionAtRest(t *testing.T) {

	// Create known sensitive marker
	marker := "SUPER_SECRET_PLAINTEXT_12345"

	// Write marker into test file inside volume via container
	cmd := exec.Command(
		"docker",
		"exec",
		"pv_test_server",
		"sh",
		"-c",
		"echo '"+marker+"' > /data/secret_test.txt",
	)

	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to write test data: %v", err)
	}

	// Locate docker volume path
	out, err := exec.Command(
		"docker",
		"volume",
		"inspect",
		"pv_test_data",
		"--format",
		"{{.Mountpoint}}",
	).Output()

	if err != nil {
		t.Fatalf("Failed to inspect volume: %v", err)
	}

	volumePath := strings.TrimSpace(string(out))

	found := false

	// Walk volume files
	err = fs.WalkDir(os.DirFS(volumePath), ".", func(path string, d fs.DirEntry, err error) error {

		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		data, err := os.ReadFile(volumePath + "/" + path)
		if err != nil {
			return nil
		}

		if strings.Contains(string(data), marker) {
			found = true
		}

		return nil
	})

	if err != nil {
		t.Fatalf("Failed scanning volume: %v", err)
	}

	if found {
		t.Fatal("Plaintext data found on disk: encryption at rest failed")
	}
}
