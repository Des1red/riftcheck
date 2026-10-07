package bootstrap

import (
	"fmt"

	instll "github.com/Des1red/goinstall/cmd"
)

const binName = "riftcheck"

func Install() error {
	if err :=
		instll.SetBinaryName(
			binName,
		); err != nil {

		return err
	}

	if err :=
		instll.Install(
			false,
			true,
		); err != nil {

		return err
	}

	fmt.Println(
		"riftcheck installed",
	)

	return nil
}
