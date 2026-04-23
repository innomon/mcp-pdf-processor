package operations

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type PdfToJsonOperation struct{}

func (o *PdfToJsonOperation) Run(args []string) error {
	fs := flag.NewFlagSet("pdf-to-json", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: pdf-to-json file.pdf")
	}

	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()

	// 1. Get Info
	f, err := os.Open(inFile)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := api.PDFInfo(f, inFile, nil, true, conf)
	if err != nil {
		return err
	}

	// 2. Try to export forms if possible
	result := make(map[string]interface{})
	result["info"] = info
	
	tmpFile := "tmp_form.json"
	if err := api.ExportFormFile(inFile, tmpFile, conf); err == nil {
		formData, err := os.ReadFile(tmpFile)
		if err == nil {
			var form interface{}
			if err := json.Unmarshal(formData, &form); err == nil {
				result["forms"] = form
			}
		}
		os.Remove(tmpFile)
	}

	output, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}

	fmt.Println(string(output))
	return nil
}

func (o *PdfToJsonOperation) Name() string { return "pdf-to-json" }

func (o *PdfToJsonOperation) Description() string {
	return "Extract information and form data from a PDF as JSON."
}
