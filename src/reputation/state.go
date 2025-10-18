package reputation

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type State struct {
	Balances      map[Address]uint
	Account2Nonce map[Address]uint

	dbFile string

	latestBlock     Block
	latestBlockHash Hash
	hasGenesisBlock bool

	HashCache   map[string]int64
	HeightCache map[uint64]int64
}

func NewStateFromDisk() (*State, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	genFilePath := filepath.Join(cwd,
		"database",
		fmt.Sprintf("%s.genesis.json", TokenTicker),
	)
	gen, err := loadGenesis(genFilePath)
	if err != nil {
		return nil, err
	}
	balances := make(map[Account]uint)
	for account, balance := range gen.Balances {
		balances[account] = balance
	}

	txDbFilePath := filepath.Join(cwd,
		"database",
		fmt.Sprintf("%s.tx.db", TokenTicker))
	f, err := os.OpenFile(txDbFilePath, os.O_APPEND|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}

	scanner := bufio.NewScanner(f)
	state := &State{balances, make([]Tx, 0), txDbFilePath, NoSnapshot}

	for scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return nil, err
		}

		var tx Tx
		json.Unmarshal(scanner.Bytes(), &tx)

		if err := state.apply(tx); err != nil {
			return nil, err
		}
	}

	return state, nil

}

func (s *State) Add(tx Tx) error {
	if err := s.apply(tx); err != nil {
		return err
	}

	s.txMempool = append(s.txMempool, tx)

	return nil
}

func (s *State) apply(tx Tx) error {
	if tx.IsReward() {
		s.Balances[tx.To] += tx.Value
		return nil
	}
	if tx.Value > s.Balances[tx.From] {
		return fmt.Errorf("insufficient balance")
	}
	s.Balances[tx.From] -= tx.Value
	s.Balances[tx.To] += tx.Value

	return nil
}

func (s *State) doSnapshot() error {
	f, err := os.OpenFile(s.dbFile, os.O_RDONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.Seek(0, 0)
	if err != nil {
		return err
	}

	fileData, err := os.ReadFile(s.dbFile)
	if err != nil {
		return err
	}

	s.snapshot = sha256.Sum256(fileData)
	return nil
}

func (s *State) Persist() (Hash, error) {
	f, err := os.OpenFile(s.dbFile, os.O_APPEND|os.O_RDWR, 0600)
	if err != nil {
		return [32]byte{}, err
	}
	defer f.Close()

	block := NewBlock(
		s.latestBlackHash,
		uint64(time.Now().Unix()),
		s.txMempool,
	)

	blockHash, err := block.Hash()
	if err != nil {
		return NoHash, err
	}

	blockFs := BlockFS{blockHash, block}

	blockFsJson, err := json.Marshal(blockFs)
	if err != nil {
		return NoHash, err
	}

	if _, err = f.Write(append(blockFsJson, '\n')); err != nil {
		return NoHash, err
	}
	s.txMempool = []Tx{}

	return s.latestBlockHash, nil

}
