package operations

import (
	"flag"
	"fmt"
	"strconv"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type GridOperation struct{}

func (o *GridOperation) Run(args []string) error {
	fs := flag.NewFlagSet("grid", flag.ContinueOnError)
	pages := fs.String("pages", "", "comma separated list of pages or ranges")
	desc := fs.String("desc", "", "grid description (e.g., 'f:A4')")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 4 {
		return fmt.Errorf("usage: grid [-pages p] [-desc d] outFile m n inFile...")
	}

	outFile := fs.Arg(0)
	m, _ := strconv.Atoi(fs.Arg(1))
	n, _ := strconv.Atoi(fs.Arg(2))
	inFiles := fs.Args()[3:]

	conf := model.NewDefaultConfiguration()
	nup, err := api.PDFGridConfig(m, n, *desc, conf)
	if err != nil {
		return err
	}

	var pageSelection []string
	if *pages != "" {
		pageSelection = []string{*pages}
	}

	if err := api.NUpFile(inFiles, outFile, pageSelection, nup, conf); err != nil {
		return err
	}

	fmt.Println("Grid created.")
	return nil
}

func (o *GridOperation) Name() string { return "grid" }
func (o *GridOperation) Description() string { return "Rearrange pages into a grid." }

type BookletOperation struct{}

func (o *BookletOperation) Run(args []string) error {
	fs := flag.NewFlagSet("booklet", flag.ContinueOnError)
	pages := fs.String("pages", "", "comma separated list of pages or ranges")
	desc := fs.String("desc", "", "booklet description")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 3 {
		return fmt.Errorf("usage: booklet [-pages p] [-desc d] outFile n inFile...")
	}

	outFile := fs.Arg(0)
	n, _ := strconv.Atoi(fs.Arg(1))
	inFiles := fs.Args()[2:]

	conf := model.NewDefaultConfiguration()
	nup, err := api.PDFBookletConfig(n, *desc, conf)
	if err != nil {
		return err
	}

	var pageSelection []string
	if *pages != "" {
		pageSelection = []string{*pages}
	}

	if err := api.BookletFile(inFiles, outFile, pageSelection, nup, conf); err != nil {
		return err
	}

	fmt.Println("Booklet created.")
	return nil
}

func (o *BookletOperation) Name() string { return "booklet" }
func (o *BookletOperation) Description() string { return "Rearrange pages into a booklet." }

type NupOperation struct{}

func (o *NupOperation) Run(args []string) error {
	fs := flag.NewFlagSet("nup", flag.ContinueOnError)
	pages := fs.String("pages", "", "comma separated list of pages or ranges")
	desc := fs.String("desc", "", "nup description")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 3 {
		return fmt.Errorf("usage: nup [-pages p] [-desc d] outFile n inFile...")
	}

	outFile := fs.Arg(0)
	n, _ := strconv.Atoi(fs.Arg(1))
	inFiles := fs.Args()[2:]

	conf := model.NewDefaultConfiguration()
	nup, err := api.PDFNUpConfig(n, *desc, conf)
	if err != nil {
		return err
	}

	var pageSelection []string
	if *pages != "" {
		pageSelection = []string{*pages}
	}

	if err := api.NUpFile(inFiles, outFile, pageSelection, nup, conf); err != nil {
		return err
	}

	fmt.Println("N-up created.")
	return nil
}

func (o *NupOperation) Name() string { return "nup" }
func (o *NupOperation) Description() string { return "Rearrange pages or images for n-up." }

type NdownOperation struct{}

func (o *NdownOperation) Run(args []string) error {
	fs := flag.NewFlagSet("ndown", flag.ContinueOnError)
	pages := fs.String("pages", "", "comma separated list of pages or ranges")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 3 {
		return fmt.Errorf("usage: ndown [-pages p] outFile n inFile")
	}

	outFile := fs.Arg(0)
	n, _ := strconv.Atoi(fs.Arg(1))
	inFile := fs.Arg(2)

	conf := model.NewDefaultConfiguration()
	var pageSelection []string
	if *pages != "" {
		pageSelection = []string{*pages}
	}

	if err := api.NDownFile(inFile, "", outFile, pageSelection, n, nil, conf); err != nil {
		return err
	}

	fmt.Println("N-down created.")
	return nil
}

func (o *NdownOperation) Name() string { return "ndown" }
func (o *NdownOperation) Description() string { return "Cut pages into n pages." }

type CutOperation struct{}

func (o *CutOperation) Run(args []string) error {
	// Cut is similar to NDown but usually more manual. 
	// In API it often maps to NDown with specific cut config.
	return (&NdownOperation{}).Run(args)
}

func (o *CutOperation) Name() string { return "cut" }
func (o *CutOperation) Description() string { return "Custom cut pages." }

type PosterOperation struct{}

func (o *PosterOperation) Run(args []string) error {
	fs := flag.NewFlagSet("poster", flag.ContinueOnError)
	pages := fs.String("pages", "", "comma separated list of pages or ranges")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 2 {
		return fmt.Errorf("usage: poster [-pages p] outFile inFile")
	}

	outFile := fs.Arg(0)
	inFile := fs.Arg(1)

	conf := model.NewDefaultConfiguration()
	var pageSelection []string
	if *pages != "" {
		pageSelection = []string{*pages}
	}

	if err := api.PosterFile(inFile, "", outFile, pageSelection, nil, conf); err != nil {
		return err
	}

	fmt.Println("Poster created.")
	return nil
}

func (o *PosterOperation) Name() string { return "poster" }
func (o *PosterOperation) Description() string { return "Create a poster." }
