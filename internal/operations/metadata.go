package operations

import (
	"flag"
	"fmt"
	"os"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type AnnotationsOperation struct{}

func (o *AnnotationsOperation) Run(args []string) error {
	fs := flag.NewFlagSet("annotations", flag.ContinueOnError)
	pages := fs.String("pages", "", "comma separated list of pages or ranges")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: annotations [-pages p] file.pdf")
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

	annots, err := api.Annotations(f, pageSelection, conf)
	if err != nil {
		return err
	}

	if len(annots) == 0 {
		fmt.Println("No annotations found.")
		return nil
	}

	for page, pgAnnots := range annots {
		fmt.Printf("Page %d: %d annotations\n", page, len(pgAnnots))
	}

	return nil
}

func (o *AnnotationsOperation) Name() string { return "annotations" }
func (o *AnnotationsOperation) Description() string { return "List annotations." }

type AttachmentsOperation struct{}

func (o *AttachmentsOperation) Run(args []string) error {
	fs := flag.NewFlagSet("attachments", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: attachments file.pdf")
	}

	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()

	f, err := os.Open(inFile)
	if err != nil {
		return err
	}
	defer f.Close()

	aa, err := api.Attachments(f, conf)
	if err != nil {
		return err
	}

	if len(aa) == 0 {
		fmt.Println("No attachments found.")
		return nil
	}

	for _, a := range aa {
		fmt.Printf("Attachment: %s\n", a.FileName)
	}

	return nil
}

func (o *AttachmentsOperation) Name() string { return "attachments" }
func (o *AttachmentsOperation) Description() string { return "List attachments." }

type PortfolioOperation struct{}

func (o *PortfolioOperation) Run(args []string) error {
	return (&AttachmentsOperation{}).Run(args)
}

func (o *PortfolioOperation) Name() string { return "portfolio" }
func (o *PortfolioOperation) Description() string { return "List portfolio attachments." }

type BookmarksOperation struct{}

func (o *BookmarksOperation) Run(args []string) error {
	fs := flag.NewFlagSet("bookmarks", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: bookmarks file.pdf")
	}

	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()

	f, err := os.Open(inFile)
	if err != nil {
		return err
	}
	defer f.Close()

	bms, err := api.Bookmarks(f, conf)
	if err != nil {
		return err
	}

	if len(bms) == 0 {
		fmt.Println("No bookmarks found.")
		return nil
	}

	var printBms func([]pdfcpu.Bookmark, int)
	printBms = func(bms []pdfcpu.Bookmark, level int) {
		for _, bm := range bms {
			for i := 0; i < level; i++ {
				fmt.Print("  ")
			}
			fmt.Printf("- %s (Page %d)\n", bm.Title, bm.PageFrom)
			if len(bm.Kids) > 0 {
				printBms(bm.Kids, level+1)
			}
		}
	}

	printBms(bms, 0)
	return nil
}

func (o *BookmarksOperation) Name() string { return "bookmarks" }
func (o *BookmarksOperation) Description() string { return "List bookmarks." }

type KeywordsOperation struct{}

func (o *KeywordsOperation) Run(args []string) error {
	fs := flag.NewFlagSet("keywords", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: keywords file.pdf")
	}

	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()

	f, err := os.Open(inFile)
	if err != nil {
		return err
	}
	defer f.Close()

	ss, err := api.Keywords(f, conf)
	if err != nil {
		return err
	}

	if len(ss) == 0 {
		fmt.Println("No keywords found.")
		return nil
	}

	for _, s := range ss {
		fmt.Println(s)
	}

	return nil
}

func (o *KeywordsOperation) Name() string { return "keywords" }
func (o *KeywordsOperation) Description() string { return "List keywords." }
