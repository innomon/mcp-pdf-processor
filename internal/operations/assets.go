package operations

import (
	"flag"
	"fmt"
	"os"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type ImagesOperation struct{}

func (o *ImagesOperation) Run(args []string) error {
	fs := flag.NewFlagSet("images", flag.ContinueOnError)
	pages := fs.String("pages", "", "comma separated list of pages or ranges")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: images [-pages p] file.pdf")
	}
	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()
	var pageSelection []string
	if *pages != "" {
		pageSelection = []string{*pages}
	}
	f, err := os.Open(inFile)
	if err != nil {
		return err
	}
	defer f.Close()
	ii, err := api.Images(f, pageSelection, conf)
	if err != nil {
		return err
	}
	if len(ii) == 0 {
		fmt.Println("No images found.")
		return nil
	}
	for i, m := range ii {
		fmt.Printf("Page %d: %d images\n", i+1, len(m))
	}
	return nil
}

func (o *ImagesOperation) Name() string { return "images" }
func (o *ImagesOperation) Description() string { return "List images." }

type FontsOperation struct{}

func (o *FontsOperation) Run(args []string) error {
	ff, err := api.ListFonts()
	if err != nil {
		return err
	}
	for _, f := range ff {
		fmt.Println(f)
	}
	return nil
}

func (o *FontsOperation) Name() string { return "fonts" }
func (o *FontsOperation) Description() string { return "List supported fonts." }

type ImportOperation struct{}

func (o *ImportOperation) Run(args []string) error {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 2 {
		return fmt.Errorf("usage: import outFile imgFile...")
	}
	outFile := fs.Arg(0)
	imgFiles := fs.Args()[1:]
	if err := api.ImportImagesFile(imgFiles, outFile, nil, nil); err != nil {
		return err
	}
	fmt.Println("Images imported.")
	return nil
}

func (o *ImportOperation) Name() string { return "import" }
func (o *ImportOperation) Description() string { return "Import images into PDF." }

type FormOperation struct{}

func (o *FormOperation) Run(args []string) error {
	fs := flag.NewFlagSet("form", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: form file.pdf")
	}
	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()
	f, err := os.Open(inFile)
	if err != nil {
		return err
	}
	defer f.Close()
	fields, err := api.FormFields(f, conf)
	if err != nil {
		return err
	}
	if len(fields) == 0 {
		fmt.Println("No form fields found.")
		return nil
	}
	for _, f := range fields {
		fmt.Printf("Field: %s (%s)\n", f.ID, f.V)
	}
	return nil
}

func (o *FormOperation) Name() string { return "form" }
func (o *FormOperation) Description() string { return "List form fields." }

type SignaturesOperation struct{}

func (o *SignaturesOperation) Run(args []string) error {
	fs := flag.NewFlagSet("signatures", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: signatures file.pdf")
	}
	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()
	ss, err := api.ValidateSignaturesFile(inFile, true, true, conf)
	if err != nil {
		return err
	}
	if len(ss) == 0 {
		fmt.Println("No signatures found.")
		return nil
	}
	for _, s := range ss {
		fmt.Println(s)
	}
	return nil
}

func (o *SignaturesOperation) Name() string { return "signatures" }
func (o *SignaturesOperation) Description() string { return "List and validate signatures." }

type CertificatesOperation struct{}

func (o *CertificatesOperation) Run(args []string) error {
	fs := flag.NewFlagSet("certificates", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: certificates file.pdf")
	}
	inFile := fs.Arg(0)
	ss, err := api.InspectCertificates([]string{inFile})
	if err != nil {
		return err
	}
	for _, s := range ss {
		fmt.Println(s)
	}
	return nil
}

func (o *CertificatesOperation) Name() string { return "certificates" }
func (o *CertificatesOperation) Description() string { return "Inspect certificates." }

type ViewerprefOperation struct{}

func (o *ViewerprefOperation) Run(args []string) error {
	fs := flag.NewFlagSet("viewerpref", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: viewerpref file.pdf")
	}
	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()
	ss, err := api.ListViewerPreferencesFile(inFile, true, false, conf)
	if err != nil {
		return err
	}
	for _, s := range ss {
		fmt.Println(s)
	}
	return nil
}

func (o *ViewerprefOperation) Name() string { return "viewerpref" }
func (o *ViewerprefOperation) Description() string { return "List viewer preferences." }

type PagelayoutOperation struct{}

func (o *PagelayoutOperation) Run(args []string) error {
	fs := flag.NewFlagSet("pagelayout", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: pagelayout file.pdf")
	}
	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()
	ss, err := api.ListPageLayoutFile(inFile, conf)
	if err != nil {
		return err
	}
	for _, s := range ss {
		fmt.Println(s)
	}
	return nil
}

func (o *PagelayoutOperation) Name() string { return "pagelayout" }
func (o *PagelayoutOperation) Description() string { return "List page layout." }

type PagemodeOperation struct{}

func (o *PagemodeOperation) Run(args []string) error {
	fs := flag.NewFlagSet("pagemode", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: pagemode file.pdf")
	}
	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()
	ss, err := api.ListPageModeFile(inFile, conf)
	if err != nil {
		return err
	}
	for _, s := range ss {
		fmt.Println(s)
	}
	return nil
}

func (o *PagemodeOperation) Name() string { return "pagemode" }
func (o *PagemodeOperation) Description() string { return "List page mode." }

type BoxesOperation struct{}

func (o *BoxesOperation) Run(args []string) error {
	fs := flag.NewFlagSet("boxes", flag.ContinueOnError)
	pages := fs.String("pages", "", "comma separated list of pages or ranges")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: boxes [-pages p] file.pdf")
	}
	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()
	var pageSelection []string
	if *pages != "" {
		pageSelection = []string{*pages}
	}
	f, err := os.Open(inFile)
	if err != nil {
		return err
	}
	defer f.Close()
	pb, err := api.Boxes(f, pageSelection, conf)
	if err != nil {
		return err
	}
	for i, b := range pb {
		fmt.Printf("Page %d: %+v\n", i+1, b)
	}
	return nil
}

func (o *BoxesOperation) Name() string { return "boxes" }
func (o *BoxesOperation) Description() string { return "List page boundaries (boxes)." }
