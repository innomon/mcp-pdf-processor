package operations

import (
	"flag"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type StampOperation struct{}

func (o *StampOperation) Run(args []string) error {
	fs := flag.NewFlagSet("stamp", flag.ContinueOnError)
	text := fs.String("text", "", "Stamp text")
	desc := fs.String("desc", "", "Stamp description (e.g., 'pos:c, s:0.5')")
	pages := fs.String("pages", "", "Comma separated list of pages or ranges")
	outFile := fs.String("out", "", "Output file")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 || *text == "" {
		return fmt.Errorf("usage: stamp -text t [-desc d] [-pages p] [-out file] file.pdf")
	}

	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()
	var pageSelection []string
	if *pages != "" {
		pageSelection = []string{*pages}
	}

	if err := api.AddTextWatermarksFile(inFile, *outFile, pageSelection, true, *text, *desc, conf); err != nil {
		return err
	}

	fmt.Println("Stamp added.")
	return nil
}

func (o *StampOperation) Name() string { return "stamp" }

func (o *StampOperation) Description() string {
	return "Add text stamps."
}
