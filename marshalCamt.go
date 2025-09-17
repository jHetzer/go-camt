package gocamt

import (
	"encoding/xml"
	"io"
	"os"
)

func ReadCamt(path string, document any) error {

	xmlFile, err := os.Open(path)
	if err != nil {
		return err
	}
	defer xmlFile.Close()
	byteData, _ := io.ReadAll(xmlFile)
	if err := xml.Unmarshal(byteData, document); err != nil {
		return err
	}

	return nil
}
