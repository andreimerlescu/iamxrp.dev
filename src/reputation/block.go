package reputation

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
)

type (
	Block struct {
		Header BlockHeader
		TXs    []Tx
	}
	BlockSigned struct {
		Header BlockHeader
		TXs    []SignedTx
	}

	BlockHeader struct {
		Parent Hash
		Number uint64
		Noonce uint64
		Time   uint64
	}
	BlockHeaderMiner struct {
		Parent Hash    `json:"parent"`
		Number uint64  `json:"number"`
		Nonce  uint32  `json:"nonce"`
		Time   uint64  `json:"time"`
		Miner  Address `json:"miner"`
	}

	BlockFS struct {
		Key   Hash  `json:"hash"`
		Value Block `json:"block"`
	}
)

func (b Block) Hash() (Hash, error) {
	blockJson, err := json.Marshal(b)
	if err != nil {
		return NoHash, err
	}
	return sha256.Sum256(blockJson), nil
}

func NewBlockSigned(parent Hash, number uint64, nonce uint32, time uint64, miner Address, txs []SignedTx) Block {
	return Block{BlockHeader{parent, number, nonce, time, miner}, txs}
}

func NewBlock(parent Hash, time uint64, txs []Tx) Block {
	return Block{BlockHeader{parent, time}, txs}
}

func IsBlockHashValid(hash Hash, miningDifficulty uint) bool {
	zeroesCount := uint(0)

	for i := uint(0); i < miningDifficulty; i++ {
		if fmt.Sprintf("%x", hash[i]) == "0" {
			zeroesCount++
		}
	}

	if fmt.Sprintf("%x", hash[miningDifficulty]) == "0" {
		return false
	}

	return zeroesCount == miningDifficulty
}

func GetBlocksAfter(blockHash Hash, dataDir string) ([]Block, error) {
	f, err := os.OpenFile(getBlocksDbFilePath(dataDir), os.O_RDONLY, 0600)
	if err != nil {
		return nil, err
	}

	blocks := make([]Block, 0)
	shouldStartCollecting := false

	if reflect.DeepEqual(blockHash, Hash{}) {
		shouldStartCollecting = true
	}

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return nil, err
		}

		var blockFs BlockFS
		err = json.Unmarshal(scanner.Bytes(), &blockFs)
		if err != nil {
			return nil, err
		}

		if shouldStartCollecting {
			blocks = append(blocks, blockFs.Value)
			continue
		}

		if blockHash == blockFs.Key {
			shouldStartCollecting = true
		}
	}

	return blocks, nil
}

// GetBlockByHeightOrHash returns the requested block by hash or height.
// It uses cached data in the State struct (HashCache / HeightCache)
func GetBlockByHeightOrHash(state *State, height uint64, hash, dataDir string) (BlockFS, error) {

	var block BlockFS

	key, ok := state.HeightCache[height]
	if hash != "" {
		key, ok = state.HashCache[hash]
	}

	if !ok {
		if hash != "" {
			return block, fmt.Errorf("invalid hash: '%v'", hash)
		}
		return block, fmt.Errorf("invalid height: '%v'", height)
	}

	f, err := os.OpenFile(getBlocksDbFilePath(dataDir), os.O_RDONLY, 0600)
	if err != nil {
		return block, err
	}
	defer f.Close()

	_, err = f.Seek(key, 0)
	if err != nil {
		return block, err
	}
	scanner := bufio.NewScanner(f)
	if scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return block, err
		}
		err = json.Unmarshal(scanner.Bytes(), &block)
		if err != nil {
			return block, err
		}
	}

	return block, nil
}
