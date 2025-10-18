package main

import (
	"log"

	"github.com/andreimerlescu/figtree/v2"
)

var (
	figs figtree.Plant
)

const (
	argCurrencyCode         = "ticker"
	argMaxSupply            = "max"
	argEnvironment          = "env"
	argEndpoint             = "endpoint"
	argScale                = "scale"
	argTransferFee          = "fee"
	argTokenName            = "name"
	argDomain               = "domain"
	argIssuer               = "issuer"
	argFaceValue            = "face"
	argInterestRate         = "rate"
	argCollateral           = "collateral"
	argJurisdiction         = "jurisdiction"
	argRegulatoryCompliance = "compliance"
	argSecurityType         = "security"
	argExternalUrl          = "url"
)

func main() {
	figs = figtree.With(figtree.Options{
		IgnoreEnvironment: true,
		ConfigFile:        "config.yaml",
	})
	figs.NewString(argCurrencyCode, "REPUTATION", "The currency code to use for the token")
	figs.NewInt64(argMaxSupply, 1_000_000_000_000_000, "The maximum supply of the token")
	figs.NewString(argEnvironment, "test", "The environment to use")
	figs.NewString(argEndpoint, "http://localhost:5005", "The endpoint to use")
	figs.NewInt64(argScale, 9, "The scale of the token")
	figs.NewInt64(argTransferFee, 0, "The transfer fee of the token")
	figs.NewString(argTokenName, "Foo Token", "The name of the token")
	figs.NewString(argIssuer, "rG1QQv2nh2gr7RCZ1P8YYcBUKCCN633jCn", "The issuer of the token")
	figs.NewInt64(argFaceValue, 1, "The face value of the token")
	figs.NewFloat64(argInterestRate, 0.0, "The interest rate of the token")
	figs.NewString(argCollateral, "I AM SOVEREIGN", "The collateral of the token")
	figs.NewString(argJurisdiction, "BECAUSE I AM SOVEREIGN", "The jurisdiction of the token")
	figs.NewString(argRegulatoryCompliance, "BY YAH'SHUA", "The regulatory compliance of the token")
	figs.NewString(argSecurityType, "Utility Token", "The security type of the token")
	figs.NewString(argDomain, "example.com", "The domain of the token")
	figs.NewString(argExternalUrl, "http://127.0.0.1:8443/metadata.json", "URL for the metadata json payload")
	if err := figs.Load(); err != nil {
		log.Fatal(err)
	}

}
