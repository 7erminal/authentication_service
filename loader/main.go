package main

import (
	_ "authentication_service/models"
	"fmt"
	"io"
	"os"

	"ariga.io/atlas-provider-beego/beegoschema"
)

func main() {
	stmts, err := beegoschema.New("postgres").Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load beego schema: %v\n", err)
		os.Exit(1)
	}
	io.WriteString(os.Stdout, stmts)
}
