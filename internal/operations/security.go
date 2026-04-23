package operations

import (
	"flag"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type EncryptOperation struct{}

func (o *EncryptOperation) Run(args []string) error {
	fs := flag.NewFlagSet("encrypt", flag.ContinueOnError)
	upw := fs.String("upw", "", "user password")
	opw := fs.String("opw", "", "owner password")
	outFile := fs.String("out", "", "output file")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: encrypt [-upw pw] [-opw pw] [-out file] file.pdf")
	}

	inFile := fs.Arg(0)
	conf := model.NewAESConfiguration(*upw, *opw, 256)

	if err := api.EncryptFile(inFile, *outFile, conf); err != nil {
		return err
	}

	fmt.Println("PDF encrypted.")
	return nil
}

func (o *EncryptOperation) Name() string { return "encrypt" }
func (o *EncryptOperation) Description() string { return "Encrypt a PDF file." }

type DecryptOperation struct{}

func (o *DecryptOperation) Run(args []string) error {
	fs := flag.NewFlagSet("decrypt", flag.ContinueOnError)
	upw := fs.String("upw", "", "user password")
	opw := fs.String("opw", "", "owner password")
	outFile := fs.String("out", "", "output file")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: decrypt [-upw pw] [-opw pw] [-out file] file.pdf")
	}

	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()
	conf.UserPW = *upw
	conf.OwnerPW = *opw

	if err := api.DecryptFile(inFile, *outFile, conf); err != nil {
		return err
	}

	fmt.Println("PDF decrypted.")
	return nil
}

func (o *DecryptOperation) Name() string { return "decrypt" }
func (o *DecryptOperation) Description() string { return "Decrypt a PDF file." }

type ChangeUpwOperation struct{}

func (o *ChangeUpwOperation) Run(args []string) error {
	fs := flag.NewFlagSet("change-upw", flag.ContinueOnError)
	opw := fs.String("opw", "", "owner password")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 3 {
		return fmt.Errorf("usage: change-upw [-opw pw] file.pdf old_upw new_upw")
	}

	inFile := fs.Arg(0)
	oldUpw := fs.Arg(1)
	newUpw := fs.Arg(2)
	
	conf := model.NewDefaultConfiguration()
	conf.OwnerPW = *opw

	if err := api.ChangeUserPasswordFile(inFile, "", oldUpw, newUpw, conf); err != nil {
		return err
	}

	fmt.Println("User password changed.")
	return nil
}

func (o *ChangeUpwOperation) Name() string { return "change-upw" }
func (o *ChangeUpwOperation) Description() string { return "Change user password." }

type ChangeOpwOperation struct{}

func (o *ChangeOpwOperation) Run(args []string) error {
	fs := flag.NewFlagSet("change-opw", flag.ContinueOnError)
	upw := fs.String("upw", "", "user password")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 3 {
		return fmt.Errorf("usage: change-opw [-upw pw] file.pdf old_opw new_opw")
	}

	inFile := fs.Arg(0)
	oldOpw := fs.Arg(1)
	newOpw := fs.Arg(2)
	
	conf := model.NewDefaultConfiguration()
	conf.UserPW = *upw

	if err := api.ChangeOwnerPasswordFile(inFile, "", oldOpw, newOpw, conf); err != nil {
		return err
	}

	fmt.Println("Owner password changed.")
	return nil
}

func (o *ChangeOpwOperation) Name() string { return "change-opw" }
func (o *ChangeOpwOperation) Description() string { return "Change owner password." }

type PermissionsOperation struct{}

func (o *PermissionsOperation) Run(args []string) error {
	fs := flag.NewFlagSet("permissions", flag.ContinueOnError)
	upw := fs.String("upw", "", "user password")
	opw := fs.String("opw", "", "owner password")
	
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: permissions [-upw pw] [-opw pw] file.pdf")
	}

	inFile := fs.Arg(0)
	conf := model.NewDefaultConfiguration()
	conf.UserPW = *upw
	conf.OwnerPW = *opw

	perms, err := api.GetPermissionsFile(inFile, conf)
	if err != nil {
		return err
	}

	if perms == nil {
		fmt.Println("No permissions restrictions.")
	} else {
		fmt.Printf("Permissions: %d\n", *perms)
	}

	return nil
}

func (o *PermissionsOperation) Name() string { return "permissions" }
func (o *PermissionsOperation) Description() string { return "Get PDF permissions." }
