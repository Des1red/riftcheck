package bootstrap

import (
	"fmt"

	instll "github.com/Des1red/goinstall/cmd"
)

func Uninstall() error {
	if err :=
		instll.SetBinaryName(
			binName,
		); err != nil {

		return err
	}

	if err :=
		instll.Uninstall(
			false,
			true,
		); err != nil {

		return err
	}

	fmt.Println(
		"riftcheck uninstalled",
	)

	return nil
}
