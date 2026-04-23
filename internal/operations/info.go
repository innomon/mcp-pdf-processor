package operations

import (
	"flag"
	"fmt"
	"os"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type InfoOperation struct{}

func (o *InfoOperation) Run(args []string) error {
	fs := flag.NewFlagSet("info", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: info file.pdf")
	}

	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()

	f, err := os.Open(inFile)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := api.PDFInfo(f, inFile, nil, true, conf)
	if err != nil {
		return err
	}

	fmt.Println(info)
	return nil
}

func (o *InfoOperation) Name() string { return "info" }

func (o *InfoOperation) Description() string {
	return "Print info about a PDF file."
}
