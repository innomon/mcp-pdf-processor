package operations

import (
	"flag"
	"fmt"
	"strconv"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type RotateOperation struct{}

func (o *RotateOperation) Run(args []string) error {
	fs := flag.NewFlagSet("rotate", flag.ContinueOnError)
	pages := fs.String("pages", "", "Comma separated list of pages or ranges")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 2 {
		return fmt.Errorf("usage: rotate [-pages p] file.pdf rotation")
	}

	inFile := fs.Arg(0)
	rotationStr := fs.Arg(1)
	rotation, err := strconv.Atoi(rotationStr)
	if err != nil {
		return fmt.Errorf("invalid rotation: %v", err)
	}

	conf := model.NewDefaultConfiguration()
	var pageSelection []string
	if *pages != "" {
		pageSelection = []string{*pages}
	}

	if err := api.RotateFile(inFile, "", rotation, pageSelection, conf); err != nil {
		return err
	}

	fmt.Printf("Rotated %s by %d degrees\n", inFile, rotation)
	return nil
}

func (o *RotateOperation) Name() string { return "rotate" }

func (o *RotateOperation) Description() string {
	return "Rotate pages."
}
