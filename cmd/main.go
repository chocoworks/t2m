package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/chocoworks/t2m/parser"
)

func main() {
	filename := os.Args[1]
	fileReader, err := os.Open(filename)
	if err != nil {
		fmt.Println("Open file failed:", err)
		return
	}
	defer fileReader.Close()

	document, err := parser.ParseThriftDocument(fileReader, filename)
	if err != nil {
		fmt.Println("Parse thrift document failed:", err)
		return
	}

	jstr, _ := json.Marshal(document)
	fmt.Println(string(jstr))
}
