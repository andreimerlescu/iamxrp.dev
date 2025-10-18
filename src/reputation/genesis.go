package reputation

import (
	"encoding/json"
	"os"
	"time"
)

var genesisJson = `{
  "genesis_time": "2025-09-25T00:00:00.000000000Z",
  "chain_id": "app.apario.reputation",
  "symbol": "REPUTATION",
  "balances": {},
}`

type Genesis struct {
	GenesisTime time.Time        `json:"genesis_time"`
	ChainID     string           `json:"chain_id"`
	Balances    map[Address]uint `json:"balances"`
	Symbol      string           `json:"symbol"`
}

func loadGenesis(path string) (Genesis, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return Genesis{}, err
	}

	var loadedGenesis Genesis
	err = json.Unmarshal(content, &loadedGenesis)
	if err != nil {
		return Genesis{}, err
	}

	return loadedGenesis, nil
}

func writeGenesisToDisk(path string, genesis []byte) error {
	return os.WriteFile(path, genesis, 0644)
}
