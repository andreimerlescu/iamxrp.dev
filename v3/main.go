package main

import (
	"fmt"

	"github.com/Peersyst/xrpl-go/pkg/crypto"
	"github.com/Peersyst/xrpl-go/xrpl/faucet"
	"github.com/Peersyst/xrpl-go/xrpl/queries/account"
	"github.com/Peersyst/xrpl-go/xrpl/rpc"
	transactions "github.com/Peersyst/xrpl-go/xrpl/transaction"
	"github.com/Peersyst/xrpl-go/xrpl/transaction/types"
	"github.com/Peersyst/xrpl-go/xrpl/wallet"
)

const (
	currencyCode = "FOO"
)

func main() {
	//
	// Configure client
	//
	fmt.Println("Setting up client...")
	cfg, err := rpc.NewClientConfig(
		"https://s.altnet.rippletest.net:51234/",
		rpc.WithFaucetProvider(faucet.NewTestnetFaucetProvider()),
	)
	if err != nil {
		panic(err)
	}

	client := rpc.NewClient(cfg)
	fmt.Println("Client configured!")
	fmt.Println()

	//
	// Configure wallets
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
	fmt.Println("Cold wallet funded!")

	hotWallet, err := wallet.New(crypto.ED25519())
	if err != nil {
		panic(err)
	}

	err = client.FundWallet(&hotWallet)
	if err != nil {
		panic(err)
	}
	fmt.Println("Hot wallet funded!")

	customerOneWallet, err := wallet.New(crypto.ED25519())
	if err != nil {
		panic(err)
	}
	err = client.FundWallet(&customerOneWallet)
	if err != nil {
		panic(err)
	}
	fmt.Println("Customer one wallet funded!")
	fmt.Println()

	fmt.Println("Wallets setup complete!")
	fmt.Println("Cold wallet:", coldWallet.ClassicAddress)
	fmt.Println("Hot wallet:", hotWallet.ClassicAddress)
	fmt.Println("Customer one wallet:", customerOneWallet.ClassicAddress)
	fmt.Println()

	currencies, err := client.GetAccountCurrencies(&account.CurrenciesRequest{
		Account: hotWallet.ClassicAddress,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("currencies = ", currencies.ReceiveCurrencies)

	//
	// Configure cold address settings
	//
	fmt.Println("Configuring cold address settings...")
	coldWalletAccountSet := &transactions.AccountSet{
		BaseTx: transactions.BaseTx{
			Account: types.Address(coldWallet.ClassicAddress),
		},
		TickSize:     types.TickSize(5),
		TransferRate: types.TransferRate(0),
		Domain:       types.Domain("6578616D706C652E636F6D"), // example.com
	}

	coldWalletAccountSet.SetAsfDefaultRipple()
	coldWalletAccountSet.SetDisallowXRP()

	coldWalletAccountSet.SetRequireDestTag()

	flattenedTx := coldWalletAccountSet.Flatten()

	err = client.Autofill(&flattenedTx)
	if err != nil {
		panic(err)
	}

	txBlob, _, err := coldWallet.Sign(flattenedTx)
	if err != nil {
		panic(err)
	}

	response, err := client.SubmitTxBlobAndWait(txBlob, false)
	if err != nil {
		panic(err)
	}

	if !response.Validated {
		fmt.Println("Cold address settings configuration failed!")
		fmt.Println("Try again!")
		fmt.Println()
		return
	}

	fmt.Println("Cold address settings configured!")
	fmt.Printf("Hash: %s\n", response.Hash.String())
	fmt.Println()

	//
	// Configure hot address settings
	//
	fmt.Println("Configuring hot address settings...")
	hotWalletAccountSet := &transactions.AccountSet{
		BaseTx: transactions.BaseTx{
			Account: types.Address(hotWallet.ClassicAddress),
		},
		Domain: types.Domain("6578616D706C652E636F6D"), // example.com
	}

	hotWalletAccountSet.SetAsfRequireAuth()
	hotWalletAccountSet.SetDisallowXRP()
	hotWalletAccountSet.SetRequireDestTag()

	flattenedTx = hotWalletAccountSet.Flatten()
	err = client.Autofill(&flattenedTx)
	if err != nil {
		panic(err)
	}

	txBlob, _, err = hotWallet.Sign(flattenedTx)
	if err != nil {
		panic(err)
	}

	response, err = client.SubmitTxBlobAndWait(txBlob, false)
	if err != nil {
		panic(err)
	}

	if !response.Validated {
		fmt.Println("Hot address settings configuration failed!")
		fmt.Println("Try again!")
		fmt.Println()
		return
	}

	fmt.Println("Hot address settings configured!")
	fmt.Printf("Hash: %s\n", response.Hash.String())
	fmt.Println()

	//
	// Create trust line from hot to cold address
	//
	fmt.Println("Creating trust line from hot to cold address...")
	hotColdTrustSet := &transactions.TrustSet{
		BaseTx: transactions.BaseTx{
			Account: types.Address(hotWallet.ClassicAddress),
		},
		LimitAmount: types.IssuedCurrencyAmount{
			Currency: currencyCode,
			Issuer:   types.Address(coldWallet.ClassicAddress),
			Value:    "100000000000000",
		},
	}

	flattenedTx = hotColdTrustSet.Flatten()
	err = client.Autofill(&flattenedTx)
	if err != nil {
		panic(err)
	}

	txBlob, _, err = hotWallet.Sign(flattenedTx)
	if err != nil {
		panic(err)
	}

	response, err = client.SubmitTxBlobAndWait(txBlob, false)
	if err != nil {
		panic(err)
	}

	if !response.Validated {
		fmt.Println("Trust line from hot to cold address creation failed!")
		fmt.Println("Try again!")
		fmt.Println()
		return
	}

	fmt.Println("Trust line from hot to cold address created!")
	fmt.Printf("Hash: %s\n", response.Hash.String())
	fmt.Println()

	//
	// Send tokens from hot wallet to customer one
	//
	fmt.Println("Sending tokens from cold wallet to customer one...")
	coldToCustomerOnePayment := &transactions.Payment{
		BaseTx: transactions.BaseTx{
			Account: types.Address(coldWallet.ClassicAddress),
		},
		Amount: types.IssuedCurrencyAmount{
			Currency: currencyCode,
			Issuer:   types.Address(coldWallet.ClassicAddress),
			Value:    "100",
		},
		Destination: types.Address(customerOneWallet.ClassicAddress),
	}

	flattenedTx = coldToCustomerOnePayment.Flatten()
	err = client.Autofill(&flattenedTx)
	if err != nil {
		panic(err)
	}

	txBlob, _, err = coldWallet.Sign(flattenedTx)
	if err != nil {
		panic(err)
	}

	response, err = client.SubmitTxBlobAndWait(txBlob, false)
	if err != nil {
		panic(err)
	}

	if !response.Validated {
		fmt.Println("Tokens not sent from cold wallet to customer one!")
		fmt.Println()
		return
	}

	fmt.Println("Tokens sent from cold wallet to customer one!")
	fmt.Printf("Hash: %s\n", response.Hash.String())
	fmt.Println()

	//
	// Try to send tokens from hot wallet to customer one
	//
	fmt.Println("Trying to send tokens from hot wallet to customer one...")
	hotToCustomerOnePayment := &transactions.Payment{
		BaseTx: transactions.BaseTx{
			Account: types.Address(hotWallet.ClassicAddress),
		},
		Amount: types.IssuedCurrencyAmount{
			Currency: currencyCode,
			Issuer:   types.Address(coldWallet.ClassicAddress),
			Value:    "100",
		},
		Destination: types.Address(customerOneWallet.ClassicAddress),
	}

	flattenedTx = hotToCustomerOnePayment.Flatten()
	err = client.Autofill(&flattenedTx)
	if err != nil {
		panic(err)
	}

	txBlob, _, err = hotWallet.Sign(flattenedTx)
	if err != nil {
		panic(err)
	}

	_, err = client.SubmitTxBlobAndWait(txBlob, false)
	if err == nil {
		return
	}

	fmt.Println("Tokens not sent from hot wallet to customer one!")
	fmt.Println()
	//
	// Try to send tokens from hot wallet to customer one
	//
	fmt.Println("Trying to send tokens from hot wallet to customer one...")
	hotToCustomerOnePayment = &transactions.Payment{
		BaseTx: transactions.BaseTx{
			Account: types.Address(hotWallet.ClassicAddress),
		},
		Amount: types.IssuedCurrencyAmount{
			Currency: currencyCode,
			Issuer:   types.Address(coldWallet.ClassicAddress),
			Value:    "100",
		},
		Destination: types.Address(customerOneWallet.ClassicAddress),
	}

	flattenedTx = hotToCustomerOnePayment.Flatten()
	err = client.Autofill(&flattenedTx)
	if err != nil {
		panic(err)
	}

	txBlob, _, err = hotWallet.Sign(flattenedTx)
	if err != nil {
		panic(err)
	}

	response, err = client.SubmitTxBlobAndWait(txBlob, false)
	if err != nil {
		panic(err)
	}

	if !response.Validated {
		fmt.Println("Tokens not sent from hot wallet to customer one!")
		fmt.Println("Try again!")
		return
	}

	fmt.Println("Tokens sent from hot wallet to customer one!")
	fmt.Printf("Hash: %s\n", response.Hash.String())
	fmt.Println()
}
