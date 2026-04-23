package operations

import (
	"flag"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type ValidateOperation struct{}

func (o *ValidateOperation) Run(args []string) error {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: validate file.pdf")
	}

	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()

	if err := api.ValidateFile(inFile, conf); err != nil {
		return err
	}

	fmt.Printf("%s validated successfully\n", inFile)
	return nil
}

func (o *ValidateOperation) Name() string { return "validate" }

func (o *ValidateOperation) Description() string {
	return "Validate a PDF file."
}
