package xrpl

import (
	"fmt"

	"github.com/Peersyst/xrpl-go/xrpl/rpc"
	transactions "github.com/Peersyst/xrpl-go/xrpl/transaction"
	"github.com/Peersyst/xrpl-go/xrpl/transaction/types"
	"github.com/Peersyst/xrpl-go/xrpl/wallet"
)

func SendTokens(client *rpc.Client, sender, receiver *wallet.Wallet, currencyCode string, currencyAmount string) {
	//
	// Send tokens from cold wallet to hot wallet
	//
	fmt.Println("Sending tokens from cold wallet to hot wallet...")
	coldToHotPayment := &transactions.Payment{
		BaseTx: transactions.BaseTx{
			Account: types.Address(sender.ClassicAddress),
		},
		Amount: types.IssuedCurrencyAmount{
			Currency: currencyCode,
			Issuer:   types.Address(sender.ClassicAddress),
			Value:    currencyAmount,
		},
		Destination:    types.Address(receiver.ClassicAddress),
		DestinationTag: types.DestinationTag(1),
	}

	flattenedTx := coldToHotPayment.Flatten()
	err := client.Autofill(&flattenedTx)
	if err != nil {
		panic(err)
	}

	txBlob, _, err := sender.Sign(flattenedTx)
	if err != nil {
		panic(err)
	}

	response, err := client.SubmitTxBlobAndWait(txBlob, false)
	if err != nil {
		panic(err)
	}

	if !response.Validated {
		fmt.Println("Tokens not sent from cold wallet to hot wallet!")
		fmt.Println("Try again!")
		fmt.Println()
		return
	}

	fmt.Println("Tokens sent from cold wallet to hot wallet!")
	fmt.Printf("Hash: %s\n", response.Hash.String())
	fmt.Println()

}
