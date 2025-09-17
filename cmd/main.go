package main

import (
	"encoding/json"
	"flag"
	"fmt"

	"github.com/TylerBrock/colorjson"
	gocamt "github.com/jHetzer/go-camt"
	gen "github.com/jHetzer/go-camt/xsdgen/xsd/camt05300112"
)

func main() {
	var data gen.Document

	path := flag.String("path", "C:/a.xml", "path to camt xml file")
	flag.Parse()

	fmt.Println("parsing file: ", *path)

	err := gocamt.ReadCamt(*path, &data)
	if err != nil {
		fmt.Println(err)
		panic(err)
		//return
	}

	b, err := json.Marshal(data)
	if err != nil {
		fmt.Println(err)
		panic(err)
		//return
	}
	var obj map[string]interface{}
	json.Unmarshal([]byte(b), &obj)

	// Make a custom formatter with indent set
	f := colorjson.NewFormatter()
	f.Indent = 4

	// Marshall the Colorized JSON
	s, _ := f.Marshal(obj)
	fmt.Println(string(s))
}
