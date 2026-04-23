package operations

import (
	"flag"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type ExtractOperation struct{}

func (o *ExtractOperation) Run(args []string) error {
	fs := flag.NewFlagSet("extract", flag.ContinueOnError)
	mode := fs.String("mode", "all", "Extraction mode: image, font, content, page, meta, all")
	outDir := fs.String("out", ".", "Output directory")
	pages := fs.String("pages", "", "Comma separated list of pages or ranges")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: extract [-mode mode] [-out dir] [-pages p] file.pdf")
	}

	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()
	
	var pageSelection []string
	if *pages != "" {
		pageSelection = []string{*pages}
	}

	var err error
	switch *mode {
	case "image":
		err = api.ExtractImagesFile(inFile, *outDir, pageSelection, conf)
	case "font":
		err = api.ExtractFontsFile(inFile, *outDir, pageSelection, conf)
	case "content":
		err = api.ExtractContentFile(inFile, *outDir, pageSelection, conf)
	case "page":
		err = api.ExtractPagesFile(inFile, *outDir, pageSelection, conf)
	case "meta":
		err = api.ExtractMetadataFile(inFile, *outDir, conf)
	case "all":
		// Sequential calls for 'all'
		if err = api.ExtractImagesFile(inFile, *outDir, pageSelection, conf); err != nil {
			return err
		}
		if err = api.ExtractFontsFile(inFile, *outDir, pageSelection, conf); err != nil {
			return err
		}
		if err = api.ExtractContentFile(inFile, *outDir, pageSelection, conf); err != nil {
			return err
		}
		if err = api.ExtractMetadataFile(inFile, *outDir, conf); err != nil {
			return err
		}
	default:
		return fmt.Errorf("invalid mode: %s", *mode)
	}

	if err != nil {
		return err
	}

	fmt.Printf("Extraction completed into %s\n", *outDir)
	return nil
}

func (o *ExtractOperation) Name() string { return "extract" }

func (o *ExtractOperation) Description() string {
	return "Extract images, fonts, content, pages or metadata."
}
