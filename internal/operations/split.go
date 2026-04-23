package operations

import (
	"flag"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type SplitOperation struct{}

func (o *SplitOperation) Run(args []string) error {
	fs := flag.NewFlagSet("split", flag.ContinueOnError)
	outDir := fs.String("out", ".", "Output directory")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: split [-out dir] file.pdf")
	}

	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()

	if err := api.SplitFile(inFile, *outDir, 1, conf); err != nil {
		return err
	}

	fmt.Printf("Split %s into %s\n", inFile, *outDir)
	return nil
}

func (o *SplitOperation) Name() string { return "split" }

func (o *SplitOperation) Description() string {
	return "Split a PDF file into single pages."
}
