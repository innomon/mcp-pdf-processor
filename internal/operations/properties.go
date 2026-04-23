package operations

import (
	"flag"
	"fmt"
	"os"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type PropertiesOperation struct{}

func (o *PropertiesOperation) Run(args []string) error {
	fs := flag.NewFlagSet("properties", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: properties file.pdf")
	}

	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()

	f, err := os.Open(inFile)
	if err != nil {
		return err
	}
	defer f.Close()

	props, err := api.Properties(f, conf)
	if err != nil {
		return err
	}

	if len(props) == 0 {
		fmt.Println("No properties found.")
		return nil
	}

	for k, v := range props {
		fmt.Printf("%s: %s\n", k, v)
	}

	return nil
}

func (o *PropertiesOperation) Name() string { return "properties" }

func (o *PropertiesOperation) Description() string {
	return "Print PDF properties."
}
