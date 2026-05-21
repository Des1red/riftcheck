package bootstrap

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func installPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not determine home directory: %w", err)
	}
	return filepath.Join(home, ".local", "bin", "riftcheck"), nil
}

func IsInstalled(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

func currentBinary() (string, error) {
	bin, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("could not determine current binary: %w", err)
	}
	return bin, nil
}

func installedVersion(path string) string {
	out, err := exec.Command(path, "--version").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func ensureDir(path string) error {
	return os.MkdirAll(filepath.Dir(path), 0755)
}

func copyBinary(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("could not read binary: %w", err)
	}
	if err := os.WriteFile(dst, data, 0755); err != nil {
		return fmt.Errorf("could not write binary: %w", err)
	}
	return nil
}

func removeFile(path string) error {
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("could not remove binary: %w", err)
	}
	return nil
}

func checkPath(installPath string) {
	dir := filepath.Dir(installPath)
	if !strings.Contains(os.Getenv("PATH"), dir) {
		fmt.Printf("warning: %s is not in your PATH\n", dir)
		fmt.Println("add this to your shell profile:")
		fmt.Printf("  export PATH=\"$PATH:%s\"\n", dir)
	}
}
