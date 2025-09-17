package gocamt


//go:generate xsdgen -pkg camt05300112 -o ./xsdgen/xsd/camt05300112/camt.go ./xsd/camt.053.001.12.xsd

// //go:generate xsdgen -pkg camt05300112 -o ./xsdgen/xsd/camt05300112/camt.go -r "AccountIdentification4Choice -> AccountIdentificationChoice" ./xsd/camt.053.001.12.xsd

//go:generate go run .\enrich_xml\ ./xsdgen/xsd/camt05300112/camt.go
