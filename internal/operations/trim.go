package operations

import (
	"flag"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type TrimOperation struct{}

func (o *TrimOperation) Run(args []string) error {
	fs := flag.NewFlagSet("trim", flag.ContinueOnError)
	pages := fs.String("pages", "", "Comma separated list of pages or ranges to keep")
	outFile := fs.String("out", "", "Output file (defaults to in_trimmed.pdf)")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 || *pages == "" {
		return fmt.Errorf("usage: trim -pages p [-out file] file.pdf")
	}

	inFile := fs.Arg(0)
	if *outFile == "" {
		*outFile = inFile[:len(inFile)-len(".pdf")] + "_trimmed.pdf"
	}

	conf := model.NewDefaultConfiguration()
	pageSelection := []string{*pages}

	if err := api.TrimFile(inFile, *outFile, pageSelection, conf); err != nil {
		return err
	}

	fmt.Printf("Trimmed PDF saved to %s\n", *outFile)
	return nil
}

func (o *TrimOperation) Name() string { return "trim" }

func (o *TrimOperation) Description() string {
	return "Create a new PDF version containing only selected pages."
}
