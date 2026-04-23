package operations

import (
	"flag"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type JsonToPdfOperation struct{}

func (o *JsonToPdfOperation) Run(args []string) error {
	fs := flag.NewFlagSet("json-to-pdf", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 2 {
		return fmt.Errorf("usage: json-to-pdf config.json output.pdf")
	}

	jsonFile := fs.Arg(0)
	outFile := fs.Arg(1)
	conf := model.NewDefaultConfiguration()

	if err := api.CreateFile("", jsonFile, outFile, conf); err != nil {
		return err
	}

	fmt.Printf("PDF created from JSON: %s\n", outFile)
	return nil
}

func (o *JsonToPdfOperation) Name() string { return "json-to-pdf" }

func (o *JsonToPdfOperation) Description() string {
	return "Convert a JSON configuration to a PDF file."
}
