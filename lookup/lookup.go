package main

import (
	"flag"
	"fmt"
	"strings"

	"github.com/Peersyst/xrpl-go/pkg/crypto"
	"github.com/Peersyst/xrpl-go/xrpl/faucet"
	"github.com/Peersyst/xrpl-go/xrpl/rpc"
	"github.com/Peersyst/xrpl-go/xrpl/transaction/types"
	"github.com/Peersyst/xrpl-go/xrpl/wallet"
	"github.com/andreimerlescu/iamxrp.dev/src/trial"
)

const (
	argChoice  string = "choice"
	argServers string = "servers"

	argAddress string = "address"
	argAction  string = "action"

	argSeed string = "seed"

	argBegins   string = "begins"
	argContains string = "contains"
	argEnds     string = "ends"

	choiceS1     string = "s1"
	choiceS2     string = "s2"
	choiceAltNet string = "altnet"
	choiceDevNet string = "devnet"

	actionBalance string = "balance"
	actionNew     string = "new"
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
	actions        = map[string]func() error{
		actionBalance: GetWalletBalance,
		actionNew:     NewAccount,
	}
	showActions = false
	action      = actionBalance
	seed        = ""

	beginsWith   string = ""
	containsThis string = ""
	endsWith     string = ""

	mew    wallet.Wallet
	cfg    *rpc.Config
	client *rpc.Client
)

func main() {
	flag.StringVar(&choice, argChoice, choice, "The choice of server to use")
	flag.BoolVar(&showServers, argServers, false, "List servers")
	flag.StringVar(&address, argAddress, address, "The address to lookup")
	flag.StringVar(&action, argAction, action, "The action to perform")
	flag.StringVar(&seed, argSeed, seed, "The seed to use")
	flag.StringVar(&beginsWith, argBegins, beginsWith, "The string to search for")
	flag.StringVar(&containsThis, argContains, containsThis, "The string to search for")
	flag.StringVar(&endsWith, argEnds, endsWith, "The string to search for")
	flag.BoolVar(&showActions, "actions", showActions, "List actions")
	flag.Parse()

	var err error

	if showServers {
		for k, v := range servers {
			println(k, v)
		}
		return
	}

	if showActions {
		for k, v := range actions {
			println(k, v)
		}
		return
	}

	fmt.Println("Setting up client...")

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

	if fn, exists := actions[action]; exists {
		if err = fn(); err != nil {
			panic(err)
		}
	}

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

func NewAccount() error {
retry:
	coldWallet, err := wallet.New(crypto.ED25519())
	if err != nil {
		return err
	}
	if len(beginsWith) > 0 {
		if !strings.HasPrefix(string(coldWallet.GetAddress()), "r"+beginsWith) {
			goto retry
		}
	}
	if len(containsThis) > 0 {
		if !strings.Contains(string(coldWallet.GetAddress()), containsThis) {
			goto retry
		}
	}
	if len(endsWith) > 0 {
		if !strings.HasSuffix(string(coldWallet.GetAddress()), endsWith) {
			goto retry
		}
	}
	err = client.FundWallet(&coldWallet)
	if err != nil {
		return err
	}
	myXRP, myDROPS, myErr := trial.XRPOnChain(client, &coldWallet)
	if myErr != nil {
		return myErr
	}
	mew = coldWallet
	form := "New Wallet Created!\nWallet %s balance:\n   - %d XRP\n   - %d drops\n"
	fmt.Printf(form, coldWallet.GetAddress(), myXRP, myDROPS)
	fmt.Println()

	fmt.Printf("ADDRESS: %s\n", coldWallet.GetAddress())
	fmt.Printf("   SEED: %s\n", coldWallet.Seed)
	return nil
}

func GetWalletBalance() error {
	err := Identify()
	if err != nil {
		return fmt.Errorf("failed to identify: %w", err)
	}
	xrp, drops, err := trial.XRPOnChain(client, &mew)
	if err != nil {
		return err
	}
	form := "Cold wallet %s balance:\n   - %d XRP\n   - %d drops\n"
	fmt.Printf(form, mew.GetAddress(), xrp, drops)
	return nil
}
