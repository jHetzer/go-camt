# go-camt
golang CAMT053 / ISO20022 structs and parser

## usage :

> go get github.com/jHetzer/go-camt

> example: [see cmd/main.go](cmd/main.go)

## development / extend :

* Download new xsd file and place into [xsd folder](xsd/)
* Update [generate.go](generate.go)
* run > go generate

Requirements
* go install aqwari.net/xml/...