package xrpl

import (
	"fmt"

	"github.com/Peersyst/xrpl-go/xrpl/rpc"
	transactions "github.com/Peersyst/xrpl-go/xrpl/transaction"
	"github.com/Peersyst/xrpl-go/xrpl/transaction/types"
	"github.com/Peersyst/xrpl-go/xrpl/wallet"
)

const (
	currencyCode = "FOO"
)

func NewTrustLine(client *rpc.Client, tokenWallet, userWallet *wallet.Wallet) {
	//
	// Create trust line from costumer one to cold address
	//
	fmt.Println("Creating trust line from customer one to cold address...")
	customerOneColdTrustSet := &transactions.TrustSet{
		BaseTx: transactions.BaseTx{
			Account: types.Address(userWallet.ClassicAddress),
		},
		LimitAmount: types.IssuedCurrencyAmount{
			Currency: currencyCode,
			Issuer:   types.Address(tokenWallet.ClassicAddress),
			Value:    "100000000000000",
		},
	}

	flattenedTx := customerOneColdTrustSet.Flatten()
	err := client.Autofill(&flattenedTx)
	if err != nil {
		panic(err)
	}

	txBlob, _, err := userWallet.Sign(flattenedTx)
	if err != nil {
		panic(err)
	}

	response, err := client.SubmitTxBlobAndWait(txBlob, false)
	if err != nil {
		panic(err)
	}

	if !response.Validated {
		fmt.Println("Trust line from customer one to cold address creation failed!")
		fmt.Println("Try again!")
		fmt.Println()
		return
	}

	fmt.Println("Trust line from customer one to cold address created!")
	fmt.Printf("Hash: %s\n", response.Hash.String())
	fmt.Println()

}
