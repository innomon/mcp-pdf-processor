package operations

import (
	"flag"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type WatermarkOperation struct{}

func (o *WatermarkOperation) Run(args []string) error {
	fs := flag.NewFlagSet("watermark", flag.ContinueOnError)
	text := fs.String("text", "", "Watermark text")
	desc := fs.String("desc", "", "Watermark description (e.g., 'pos:c, s:0.5')")
	pages := fs.String("pages", "", "Comma separated list of pages or ranges")
	outFile := fs.String("out", "", "Output file")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 || *text == "" {
		return fmt.Errorf("usage: watermark -text t [-desc d] [-pages p] [-out file] file.pdf")
	}

	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()
	var pageSelection []string
	if *pages != "" {
		pageSelection = []string{*pages}
	}

	if err := api.AddTextWatermarksFile(inFile, *outFile, pageSelection, false, *text, *desc, conf); err != nil {
		return err
	}

	fmt.Println("Watermark added.")
	return nil
}

func (o *WatermarkOperation) Name() string { return "watermark" }

func (o *WatermarkOperation) Description() string {
	return "Add text watermarks."
}
