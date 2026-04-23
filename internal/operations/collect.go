package operations

import (
	"flag"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type CollectOperation struct{}

func (o *CollectOperation) Run(args []string) error {
	fs := flag.NewFlagSet("collect", flag.ContinueOnError)
	pages := fs.String("pages", "", "Comma separated list of pages or ranges to collect")
	outFile := fs.String("out", "", "Output file (defaults to in_collected.pdf)")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 || *pages == "" {
		return fmt.Errorf("usage: collect -pages p [-out file] file.pdf")
	}

	inFile := fs.Arg(0)
	if *outFile == "" {
		*outFile = inFile[:len(inFile)-len(".pdf")] + "_collected.pdf"
	}

	conf := model.NewDefaultConfiguration()
	pageSelection := []string{*pages}

	if err := api.CollectFile(inFile, *outFile, pageSelection, conf); err != nil {
		return err
	}

	fmt.Printf("Collected PDF saved to %s\n", *outFile)
	return nil
}

func (o *CollectOperation) Name() string { return "collect" }

func (o *CollectOperation) Description() string {
	return "Create a new PDF version containing selected pages."
}
