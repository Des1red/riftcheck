package bootstrap

import (
	"fmt"
	"riftcheck/internal/models"
)

func update(src, dst string) error {
	installed := installedVersion(dst)

	if installed == models.Version {
		fmt.Printf("already up to date (%s)\n", models.Version)
		return nil
	}

	fmt.Printf("updating %s → %s\n", installed, models.Version)

	if err := copyBinary(src, dst); err != nil {
		return err
	}

	fmt.Printf("updated to %s\n", dst)
	return nil
}
