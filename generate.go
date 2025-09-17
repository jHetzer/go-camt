package gocamt

//go:generate xsdgen -pkg camt05300101 -o ./xsdgen/xsd/camt05300101/camt.go ./xsd/camt.053.001.01.xsd
//go:generate xsdgen -pkg camt05300102 -o ./xsdgen/xsd/camt05300102/camt.go ./xsd/camt.053.001.02.xsd
//go:generate xsdgen -pkg camt05300103 -o ./xsdgen/xsd/camt05300103/camt.go ./xsd/camt.053.001.03.xsd
//go:generate xsdgen -pkg camt05300104 -o ./xsdgen/xsd/camt05300104/camt.go ./xsd/camt.053.001.04.xsd
//go:generate xsdgen -pkg camt05300105 -o ./xsdgen/xsd/camt05300105/camt.go ./xsd/camt.053.001.05.xsd
//go:generate xsdgen -pkg camt05300106 -o ./xsdgen/xsd/camt05300106/camt.go ./xsd/camt.053.001.06.xsd
//go:generate xsdgen -pkg camt05300107 -o ./xsdgen/xsd/camt05300107/camt.go ./xsd/camt.053.001.07.xsd
//go:generate xsdgen -pkg camt05300108 -o ./xsdgen/xsd/camt05300108/camt.go ./xsd/camt.053.001.08.xsd
//go:generate xsdgen -pkg camt05300109 -o ./xsdgen/xsd/camt05300109/camt.go ./xsd/camt.053.001.09.xsd
//go:generate xsdgen -pkg camt05300110 -o ./xsdgen/xsd/camt05300110/camt.go ./xsd/camt.053.001.10.xsd
//go:generate xsdgen -pkg camt05300111 -o ./xsdgen/xsd/camt05300111/camt.go ./xsd/camt.053.001.11.xsd
//go:generate xsdgen -pkg camt05300112 -o ./xsdgen/xsd/camt05300112/camt.go ./xsd/camt.053.001.12.xsd

// //go:generate xsdgen -pkg camt05300112 -o ./xsdgen/xsd/camt05300112/camt.go -r "AccountIdentification4Choice -> AccountIdentificationChoice" ./xsd/camt.053.001.12.xsd

//go:generate go run .\enrich_xml\ ./xsdgen/xsd/camt05300101/camt.go
//go:generate go run .\enrich_xml\ ./xsdgen/xsd/camt05300102/camt.go
//go:generate go run .\enrich_xml\ ./xsdgen/xsd/camt05300103/camt.go
//go:generate go run .\enrich_xml\ ./xsdgen/xsd/camt05300104/camt.go
//go:generate go run .\enrich_xml\ ./xsdgen/xsd/camt05300105/camt.go
//go:generate go run .\enrich_xml\ ./xsdgen/xsd/camt05300106/camt.go
//go:generate go run .\enrich_xml\ ./xsdgen/xsd/camt05300107/camt.go
//go:generate go run .\enrich_xml\ ./xsdgen/xsd/camt05300108/camt.go
//go:generate go run .\enrich_xml\ ./xsdgen/xsd/camt05300109/camt.go
//go:generate go run .\enrich_xml\ ./xsdgen/xsd/camt05300110/camt.go
//go:generate go run .\enrich_xml\ ./xsdgen/xsd/camt05300111/camt.go
//go:generate go run .\enrich_xml\ ./xsdgen/xsd/camt05300112/camt.go
