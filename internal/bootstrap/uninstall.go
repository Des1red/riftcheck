package bootstrap

import "fmt"

func Uninstall() error {
	dst, err := installPath()
	if err != nil {
		return err
	}

	if !IsInstalled(dst) {
		fmt.Println("riftcheck is not installed")
		return nil
	}

	if err := removeFile(dst); err != nil {
		return err
	}

	fmt.Println("riftcheck uninstalled")
	return nil
}
