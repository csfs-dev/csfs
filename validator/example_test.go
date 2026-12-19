package validator_test

import (
	"fmt"

	"github.com/csfs-dev/csfs/validator"
)

func ExampleValidateFile() {
	errs, err := validator.ValidateFile("../examples/minimal/software-factory.yaml")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(len(errs), "errors")
	// Output: 0 errors
}

func ExampleValidateTree() {
	errs, err := validator.ValidateTree("../examples/minimal")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(len(errs), "errors")
	// Output: 0 errors
}
