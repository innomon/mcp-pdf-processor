package operations

import (
	"flag"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type MergeOperation struct{}

func (o *MergeOperation) Run(args []string) error {
	fs := flag.NewFlagSet("merge", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 2 {
		return fmt.Errorf("usage: merge out.pdf in1.pdf in2.pdf ...")
	}

	outFile := fs.Arg(0)
	inFiles := fs.Args()[1:]
	conf := model.NewDefaultConfiguration()

	if err := api.MergeCreateFile(inFiles, outFile, false, conf); err != nil {
		return err
	}

	fmt.Printf("Merged into %s\n", outFile)
	return nil
}

func (o *MergeOperation) Name() string { return "merge" }

func (o *MergeOperation) Description() string {
	return "Merge multiple PDF files into one."
}
