package main

import (
	"flag"
	"fmt"

	"github.com/Peersyst/xrpl-go/xrpl/faucet"
	"github.com/Peersyst/xrpl-go/xrpl/rpc"
	"github.com/Peersyst/xrpl-go/xrpl/transaction/types"
	"github.com/Peersyst/xrpl-go/xrpl/wallet"
)

const (
	argChoice  string = "choice"
	argServers string = "servers"

	argAddress string = "address"
	argSeed    string = "seed"

	choiceS1     string = "s1"
	choiceS2     string = "s2"
	choiceAltNet string = "altnet"
	choiceDevNet string = "devnet"
)

var (
	servers = map[string]string{
		choiceAltNet: "https://s.altnet.rippletest.net:51234",
		choiceDevNet: "https://s.devnet.rippletest.net:51234",
		choiceS1:     "https://s1.ripple.com:51234",
		choiceS2:     "https://s2.ripple.com:51234",
	}
	choice      = choiceAltNet
	showServers = false

	address string = ""
	seed           = ""

	mew    wallet.Wallet
	cfg    *rpc.Config
	client *rpc.Client
)

func main() {
	flag.StringVar(&choice, argChoice, choice, "The choice of server to use")
	flag.BoolVar(&showServers, argServers, false, "List servers")
	flag.StringVar(&address, argAddress, address, "The address to lookup")
	flag.StringVar(&seed, argSeed, seed, "The seed to use")
	flag.Parse()

	var err error

	if showServers {
		for k, v := range servers {
			println(k, v)
		}
		return
	}

	if choice == choiceS1 || choice == choiceS2 {
		cfg, err = rpc.NewClientConfig(servers[choice])
	} else {
		cfg, err = rpc.NewClientConfig(
			servers[choice],
			rpc.WithFaucetProvider(faucet.NewTestnetFaucetProvider()),
		)
	}
	if err != nil {
		panic(err)
	}

	client = rpc.NewClient(cfg)
	fmt.Println("Client configured!")
	fmt.Println()

}

func Identify() error {
	if len(seed) == 0 {
		mew = wallet.Wallet{
			ClassicAddress: types.Address(address),
		}
		return nil
	}
	w, err := wallet.FromSeed(seed, address)
	if err != nil {
		return err
	}
	mew = w
	return nil
}

func Mint() error {
	var scale uint8 = 9
	var transferFee uint16 = 0
	var maximumAmount types.XRPCurrencyAmount = 1_000_000_000 // 1B

	meta := map[string]any{
		"Name":                 "US Treasury Bill Token",
		"Identifier":           "USTBT",
		"Issuer":               "US Treasury",
		"IssueDate":            "2024-03-25",
		"MaturityDate":         "2025-03-25",
		"FaceValue":            1000,
		"InterestRate":         2.5,
		"InterestFrequency":    "Quarterly",
		"Collateral":           "US Government",
		"Jurisdiction":         "United States",
		"RegulatoryCompliance": "SEC Regulations",
		"SecurityType":         "Treasury Bill",
		"ExternalUrl":          "https://example.com/t-bill-token-metadata.json",
	}

	fmt.Println(scale, transferFee, maximumAmount, meta)
	return nil
}
