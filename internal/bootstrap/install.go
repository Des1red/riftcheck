package bootstrap

import (
	"fmt"
	"riftcheck/internal/models"
)

func Install() error {
	dst, err := installPath()
	if err != nil {
		return err
	}

	src, err := currentBinary()
	if err != nil {
		return err
	}

	if err := ensureDir(dst); err != nil {
		return fmt.Errorf("could not create install directory: %w", err)
	}

	if IsInstalled(dst) {
		if src == dst {
			fmt.Println("to update, run: git pull && go run . --install from the source directory")
			return nil
		}
		return update(src, dst)
	}

	fmt.Printf("installing riftcheck %s\n", models.Version)

	if err := copyBinary(src, dst); err != nil {
		return err
	}

	fmt.Printf("installed to %s\n", dst)
	checkPath(dst)

	return nil
}
