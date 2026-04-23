package operations

import (
	"flag"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type OptimizeOperation struct{}

func (o *OptimizeOperation) Run(args []string) error {
	fs := flag.NewFlagSet("optimize", flag.ContinueOnError)
	outFile := fs.String("out", "", "Output file (defaults to in_optimized.pdf)")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: optimize [-out file] file.pdf")
	}

	inFile := fs.Arg(0)
	if *outFile == "" {
		*outFile = inFile[:len(inFile)-len(".pdf")] + "_optimized.pdf"
	}

	conf := model.NewDefaultConfiguration()

	if err := api.OptimizeFile(inFile, *outFile, conf); err != nil {
		return err
	}

	fmt.Printf("Optimized PDF saved to %s\n", *outFile)
	return nil
}

func (o *OptimizeOperation) Name() string { return "optimize" }

func (o *OptimizeOperation) Description() string {
	return "Optimize a PDF file."
}
