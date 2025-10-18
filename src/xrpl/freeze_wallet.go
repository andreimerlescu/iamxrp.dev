package xrpl

import (
	"fmt"

	"github.com/Peersyst/xrpl-go/xrpl/rpc"
	transactions "github.com/Peersyst/xrpl-go/xrpl/transaction"
	"github.com/Peersyst/xrpl-go/xrpl/transaction/types"
	"github.com/Peersyst/xrpl-go/xrpl/wallet"
)

func FreezeWallet(client *rpc.Client, xrpWallet *wallet.Wallet) {
	//
	// Freeze cold wallet
	//
	fmt.Println("Freezing cold wallet...")
	freezeColdWallet := &transactions.AccountSet{
		BaseTx: transactions.BaseTx{
			Account: types.Address(xrpWallet.ClassicAddress),
		},
	}

	freezeColdWallet.SetAsfGlobalFreeze()

	flattenedTx := freezeColdWallet.Flatten()
	err := client.Autofill(&flattenedTx)
	if err != nil {
		panic(err)
	}

	txBlob, _, err := xrpWallet.Sign(flattenedTx)
	if err != nil {
		panic(err)
	}

	response, err := client.SubmitTxBlobAndWait(txBlob, false)
	if err != nil {
		panic(err)
	}

	if !response.Validated {
		fmt.Println("Cold wallet freezing failed!")
		fmt.Printf("Hash: %s\n", response.Hash.String())
		fmt.Println()
		return
	}

	fmt.Println("Cold wallet frozen!")
	fmt.Printf("Hash: %s\n", response.Hash.String())
	fmt.Println()

}
