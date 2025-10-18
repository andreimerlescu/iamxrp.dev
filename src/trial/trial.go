package trial

import (
	"fmt"
	"strconv"

	"github.com/Peersyst/xrpl-go/xrpl/currency"
	"github.com/Peersyst/xrpl-go/xrpl/queries/account"
	requests "github.com/Peersyst/xrpl-go/xrpl/queries/transactions"
	"github.com/Peersyst/xrpl-go/xrpl/rpc"
	transactions "github.com/Peersyst/xrpl-go/xrpl/transaction"
	"github.com/Peersyst/xrpl-go/xrpl/transaction/types"
	"github.com/Peersyst/xrpl-go/xrpl/wallet"
)

type Token struct {
	TrustLine  types.Address
	Ticker     string
	Blackholed bool
	Limit      uint64
}

func TokenOnChain(client *rpc.Client, account *wallet.Wallet, txn *transactions.MPTokenIssuanceCreate) (*requests.TxResponse, error) {
	flattened := txn.Flatten()
	err := client.Autofill(&flattened)
	if err != nil {
		return nil, fmt.Errorf("client.Autofill threw err: %w", err)
	}

	blob, _, err := account.Sign(flattened)
	if err != nil {
		return nil, fmt.Errorf("account.Sign threw err: %w", err)
	}

	response, err := client.SubmitTxBlobAndWait(blob, false)
	if err != nil {
		return nil, fmt.Errorf("client.SubmitTxBlobAndWait threw err: %w", err)
	}

	if !response.Validated {
		return nil, fmt.Errorf("transaction failed to validate")
	}

	return response, nil
}

func SetOnChain(client *rpc.Client, account *wallet.Wallet, txn *transactions.AccountSet) (*requests.TxResponse, error) {
	flattened := txn.Flatten()
	err := client.Autofill(&flattened)
	if err != nil {
		return nil, fmt.Errorf("client.Autofill threw err: %w", err)
	}

	blob, _, err := account.Sign(flattened)
	if err != nil {
		return nil, fmt.Errorf("account.Sign threw err: %w", err)
	}

	response, err := client.SubmitTxBlobAndWait(blob, false)
	if err != nil {
		return nil, fmt.Errorf("client.SubmitTxBlobAndWait threw err: %w", err)
	}

	if !response.Validated {
		return nil, fmt.Errorf("transaction failed to validate")
	}

	return response, nil
}

func TrustOnChain(client *rpc.Client, account *wallet.Wallet, txn *transactions.TrustSet) (*requests.TxResponse, error) {
	flattened := txn.Flatten()
	err := client.Autofill(&flattened)
	if err != nil {
		return nil, fmt.Errorf("client.Autofill threw err: %w", err)
	}

	blob, _, err := account.Sign(flattened)
	if err != nil {
		return nil, fmt.Errorf("account.Sign threw err: %w", err)
	}

	response, err := client.SubmitTxBlobAndWait(blob, false)
	if err != nil {
		return nil, fmt.Errorf("client.SubmitTxBlobAndWait threw err: %w", err)
	}

	if !response.Validated {
		return nil, fmt.Errorf("transaction failed to validate")
	}

	return response, nil
}

func XRPOnChain(client *rpc.Client, customer *wallet.Wallet) (uint64, uint64, error) {
	info, err := client.GetAccountInfo(&account.InfoRequest{
		Account: customer.GetAddress(),
	})
	if err != nil {
		return 0, 0, fmt.Errorf("client.GetAccountInfo threw err: %w", err)
	}
	drops := info.AccountData.Balance.String()
	xrp, err := currency.DropsToXrp(drops)
	if err != nil {
		return 0, 0, fmt.Errorf("currency.DropsToXrp threw err: %w", err)
	}
	d, err := strconv.ParseUint(drops, 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("strconv.ParseUint threw err: %w", err)
	}
	x, err := strconv.ParseUint(xrp, 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("strconv.ParseUint threw err: %w", err)
	}
	return x, d, nil
}

func RunOnChain(client *rpc.Client, account *wallet.Wallet, txn *transactions.Payment) (*requests.TxResponse, error) {
	flattened := txn.Flatten()
	err := client.Autofill(&flattened)
	if err != nil {
		return nil, fmt.Errorf("client.Autofill threw err: %w", err)
	}

	blob, _, err := account.Sign(flattened)
	if err != nil {
		return nil, fmt.Errorf("account.Sign threw err: %w", err)
	}

	response, err := client.SubmitTxBlobAndWait(blob, false)
	if err != nil {
		return nil, fmt.Errorf("client.SubmitTxBlobAndWait threw err: %w", err)
	}

	if !response.Validated {
		return nil, fmt.Errorf("transaction failed to validate")
	}

	return response, nil
}
