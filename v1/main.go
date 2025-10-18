package main

import (
	"encoding/json"
	"flag"
	"fmt"

	"github.com/Peersyst/xrpl-go/pkg/crypto"
	"github.com/Peersyst/xrpl-go/xrpl/currency"
	"github.com/Peersyst/xrpl-go/xrpl/faucet"
	"github.com/Peersyst/xrpl-go/xrpl/queries/account"
	"github.com/Peersyst/xrpl-go/xrpl/rpc"
	transactions "github.com/Peersyst/xrpl-go/xrpl/transaction"
	"github.com/Peersyst/xrpl-go/xrpl/transaction/types"
	"github.com/Peersyst/xrpl-go/xrpl/wallet"
	"github.com/andreimerlescu/iamxrp.dev/src/trial"
)

func main() {
	retries := 0
	currencyCode := "FOO"
	use := "https://s.altnet.rippletest.net:51234/"

	//
	//
	//

	flag.StringVar(&currencyCode, "currency", currencyCode, "Currency code")
	flag.IntVar(&retries, "retries", retries, "Number of retries")
	flag.StringVar(&use, "use", use, "Use")
	flag.Parse()

	fmt.Println("Setting up client...")
	cfg, err := rpc.NewClientConfig(
		use,
		rpc.WithFaucetProvider(faucet.NewTestnetFaucetProvider()),
	)
	if err != nil {
		panic(err)
	}

	//
	//
	//

	client := rpc.NewClient(cfg)
	fmt.Println("Client configured!")
	fmt.Println()

	//
	//
	//

	fmt.Println("Setting up wallets...")
	coldWallet, err := wallet.New(crypto.ED25519())
	if err != nil {
		panic(err)
	}
	err = client.FundWallet(&coldWallet)
	if err != nil {
		panic(err)
	}
	myXRP, myDROPS, myErr := trial.XRPOnChain(client, &coldWallet)
	if myErr != nil {
		panic(myErr)
	}
	fmt.Printf("Cold wallet %s balance:\n   - %d XRP\n   - %d drops\n", coldWallet.GetAddress(), myXRP, myDROPS)

	//
	//
	//

	hotWallet, err := wallet.New(crypto.ED25519())
	if err != nil {
		panic(err)
	}
	err = client.FundWallet(&hotWallet)
	if err != nil {
		panic(err)
	}
	myXRP, myDROPS, myErr = trial.XRPOnChain(client, &hotWallet)
	if myErr != nil {
		panic(myErr)
	}
	fmt.Printf("Hot wallet %s balance:\n   - %d XRP\n   - %d drops\n", hotWallet.GetAddress(), myXRP, myDROPS)

	//
	//
	//

	customerOneWallet, err := wallet.New(crypto.ED25519())
	if err != nil {
		panic(err)
	}
	err = client.FundWallet(&customerOneWallet)
	if err != nil {
		panic(err)
	}
	myXRP, myDROPS, myErr = trial.XRPOnChain(client, &customerOneWallet)
	if myErr != nil {
		panic(myErr)
	}
	fmt.Printf("Customer One wallet %s balance:\n   - %d XRP\n   - %d drops\n", customerOneWallet.GetAddress(), myXRP, myDROPS)
	fmt.Println()

	//
	//
	//

	fmt.Println("Configuring cold address settings...")
	hexDomain := currency.ConvertStringToHex("example.com")

	coldWalletAccountSet := &transactions.AccountSet{
		BaseTx: transactions.BaseTx{
			Account: coldWallet.GetAddress(),
		},
		TickSize:     types.TickSize(5),
		TransferRate: types.TransferRate(0),
		Domain:       types.Domain(hexDomain),
	}
	coldWalletAccountSet.SetAsfDefaultRipple()
	coldWalletAccountSet.SetDisallowXRP()
	coldWalletAccountSet.SetRequireDestTag()

retry1:
	response, err := trial.SetOnChain(client, &coldWallet, coldWalletAccountSet)
	if err != nil {
		fmt.Println(err)
		retries++
		if retries > 10 {
			return
		}
		goto retry1
	}
	retries = 0

	fmt.Println("Cold address settings configured!")
	fmt.Printf("Hash: %s\n", response.Hash.String())
	fmt.Println()

	//
	//
	//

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
	contents, err := json.Marshal(meta)
	if err != nil {
		panic(err)
	}
	metaHex := currency.ConvertStringToHex(string(contents))
	mpt := &transactions.MPTokenIssuanceCreate{
		BaseTx: transactions.BaseTx{
			Account: coldWallet.GetAddress(),
		},
		AssetScale:      &scale,
		TransferFee:     &transferFee,
		MaximumAmount:   &maximumAmount,
		MPTokenMetadata: &metaHex,
	}
retry11:
	response, err = trial.TokenOnChain(client, &coldWallet, mpt)
	if err != nil {
		fmt.Println(err)
		retries++
		if retries > 10 {
			return
		}
		goto retry11
	}
	retries = 0
	fmt.Printf("MPTokenIssuanceCreate transaction submitted!\nHash: %s\n", response.Hash.String())
	fmt.Println()

	//
	//
	//

	fmt.Println("Configuring hot address settings...")
	hotWalletAccountSet := &transactions.AccountSet{
		BaseTx: transactions.BaseTx{
			Account: hotWallet.GetAddress(),
		},
		Domain: &hexDomain,
	}
	hotWalletAccountSet.SetAsfRequireAuth()
	hotWalletAccountSet.SetDisallowXRP()
	hotWalletAccountSet.SetRequireDestTag()
	hotWalletAccountSet.SetAsfDisableMaster()
retry2:
	response, err = trial.SetOnChain(client, &hotWallet, hotWalletAccountSet)
	if err != nil {
		fmt.Println(err)
		retries++
		if retries > 10 {
			return
		}
		goto retry2
	}
	retries = 0
	fmt.Printf("Hot address settings configured! Hash: %s\n", response.Hash.String())
	fmt.Println()

	//
	//
	//

	fmt.Println("Creating trust line from hot to cold address...")
	hotColdTrustSet := &transactions.TrustSet{
		BaseTx: transactions.BaseTx{
			Account: hotWallet.GetAddress(),
		},
		LimitAmount: types.IssuedCurrencyAmount{
			Currency: currencyCode,
			Issuer:   coldWallet.GetAddress(),
			Value:    "100000000000000",
		},
	}
retry3:
	response, err = trial.TrustOnChain(client, &hotWallet, hotColdTrustSet)
	if err != nil {
		fmt.Println(err)
		retries++
		if retries > 10 {
			return
		}
		goto retry3
	}
	retries = 0
	fmt.Println("Trust line from hot to cold address created!")
	fmt.Printf("Hash: %s\n", response.Hash.String())
	fmt.Println()

	//
	//
	//

	fmt.Println("Creating trust line from customer one to cold address...")
	customerColdTrustSet := &transactions.TrustSet{
		BaseTx: transactions.BaseTx{
			Account: customerOneWallet.GetAddress(),
		},
		LimitAmount: types.IssuedCurrencyAmount{
			Currency: currencyCode,
			Issuer:   coldWallet.GetAddress(),
			Value:    "100000000000000",
		},
	}

retry4:
	response, err = trial.TrustOnChain(client, &customerOneWallet, customerColdTrustSet)
	if err != nil {
		fmt.Println(err)
		retries++
		if retries > 10 {
			return
		}
		goto retry4
	}
	retries = 0

	fmt.Println("Trust line from customer one to cold address created!")
	fmt.Printf("Hash: %s\n", response.Hash.String())
	fmt.Println()

	//
	//
	//

	fmt.Println("Sending 1M tokens from cold wallet to customer one wallet...")
	coldToCustomerOnePayment := &transactions.Payment{
		BaseTx: transactions.BaseTx{
			Account: coldWallet.GetAddress(),
		},
		Amount: types.IssuedCurrencyAmount{
			Currency: currencyCode,
			Issuer:   coldWallet.GetAddress(),
			Value:    "1000000",
		},
		Destination: customerOneWallet.GetAddress(),
	}

retry5:
	response, err = trial.RunOnChain(client, &coldWallet, coldToCustomerOnePayment)
	if err != nil {
		fmt.Println(err)
		retries++
		if retries > 10 {
			return
		}
		goto retry5
	}
	retries = 0

	fmt.Printf("1M Tokens sent from cold wallet to customer one! Hash: %s\n", response.Hash.String())
	fmt.Println()

	//
	//
	//

	fmt.Println("Sending 1M tokens from cold wallet to hot wallet...")
	coldToHotPayment := &transactions.Payment{
		BaseTx: transactions.BaseTx{
			Account: coldWallet.GetAddress(),
		},
		Amount: types.IssuedCurrencyAmount{
			Currency: currencyCode,
			Issuer:   coldWallet.GetAddress(),
			Value:    "1000000",
		},
		Destination: hotWallet.GetAddress(),
	}

retry6:
	response, err = trial.RunOnChain(client, &coldWallet, coldToHotPayment)
	if err != nil {
		fmt.Println(err)
		retries++
		if retries > 10 {
			return
		}
		goto retry6
	}
	retries = 0

	fmt.Printf("1M Tokens sent from cold wallet to customer one! Hash: %s\n", response.Hash.String())
	fmt.Println()

	//
	//
	//

	fmt.Println("Trying to send 500K tokens from hot wallet to customer one wallet...")
	hotToCustomerOnePayment := &transactions.Payment{
		BaseTx: transactions.BaseTx{
			Account: hotWallet.GetAddress(),
		},
		Amount: types.IssuedCurrencyAmount{
			Currency: currencyCode,
			Issuer:   coldWallet.GetAddress(),
			Value:    "500000",
		},
		Destination: customerOneWallet.GetAddress(),
	}
retry7:
	response, err = trial.RunOnChain(client, &hotWallet, hotToCustomerOnePayment)
	if err != nil {
		fmt.Println(err)
		retries++
		if retries > 10 {
			return
		}
		goto retry7
	}
	retries = 0

	fmt.Println("Tokens not sent from hot wallet to customer one!")
	fmt.Println()

	//
	//
	//

	fmt.Println("Trying to send tokens from hot wallet to customer one...")
	hotToCustomerOnePayment = &transactions.Payment{
		BaseTx: transactions.BaseTx{
			Account: hotWallet.GetAddress(),
		},
		Amount: types.IssuedCurrencyAmount{
			Currency: currencyCode,
			Issuer:   coldWallet.GetAddress(),
			Value:    "100",
		},
		Destination: customerOneWallet.GetAddress(),
	}
retry8:
	response, err = trial.RunOnChain(client, &hotWallet, hotToCustomerOnePayment)
	if err != nil {
		fmt.Println(err)
		retries++
		if retries > 10 {
			return
		}
		goto retry8
	}
	retries = 0

	fmt.Println("Tokens sent from hot wallet to customer one!")
	fmt.Printf("Hash: %s\n", response.Hash.String())
	fmt.Println()

	//
	//
	//

	currencies, err := client.GetAccountCurrencies(&account.CurrenciesRequest{
		Account: hotWallet.GetAddress(),
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("hotWallet currencies = ", currencies.ReceiveCurrencies)
	fmt.Println()

	currencies, err = client.GetAccountCurrencies(&account.CurrenciesRequest{
		Account: coldWallet.GetAddress(),
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("coldWallet currencies = ", currencies.ReceiveCurrencies)
	fmt.Println()

	currencies, err = client.GetAccountCurrencies(&account.CurrenciesRequest{
		Account: customerOneWallet.GetAddress(),
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("customerOneWallet currencies = ", currencies.ReceiveCurrencies)
	fmt.Println()

}
