package reputation

import (
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/json"
	"time"
)

type Tx struct {
	From  Address `json:"from"`
	To    Address `json:"to"`
	Value uint    `json:"value"`
	Nonce uint    `json:"nonce"`
	Data  string  `json:"data"`
	Time  uint64  `json:"time"`
}

type SignedTx struct {
	Tx
	Sig []byte `json:"signature"`
}

func NewTx(from, to Address, value, nonce uint, data string) Tx {
	return Tx{from, to, value, nonce, data, uint64(time.Now().Unix())}
}

func NewBaseTx(from, to Address, value, nonce uint, data string) Tx {
	return NewTx(from, to, value, nonce, data)
}

func NewSignedTx(tx Tx, sig []byte) SignedTx {
	return SignedTx{tx, sig}
}

func (t Tx) IsReward() bool {
	return t.Data == "reward"
}

func (t Tx) Cost() uint {
	return t.Value
}

func (t Tx) Hash() (Hash, error) {
	txJson, err := t.Encode()
	if err != nil {
		return NoHash, err
	}

	return sha256.Sum256(txJson), nil
}

func (t Tx) Encode() ([]byte, error) {
	return json.Marshal(t)
}

func (t Tx) MarshalJSON() ([]byte, error) {
	type legacyTx struct {
		From  Address `json:"from"`
		To    Address `json:"to"`
		Value uint    `json:"value"`
		Nonce uint    `json:"nonce"`
		Data  string  `json:"data"`
		Time  uint64  `json:"time"`
	}
	return json.Marshal(legacyTx{
		From:  t.From,
		To:    t.To,
		Value: t.Value,
		Nonce: t.Nonce,
		Data:  t.Data,
		Time:  t.Time,
	})
}

func (t SignedTx) MarshalJSON() ([]byte, error) {
	type legacyTx struct {
		From  Address `json:"from"`
		To    Address `json:"to"`
		Value uint    `json:"value"`
		Nonce uint    `json:"nonce"`
		Data  string  `json:"data"`
		Time  uint64  `json:"time"`
		Sig   []byte  `json:"signature"`
	}
	return json.Marshal(legacyTx{
		From:  t.From,
		To:    t.To,
		Value: t.Value,
		Nonce: t.Nonce,
		Data:  t.Data,
		Time:  t.Time,
		Sig:   t.Sig,
	})
}

func (t SignedTx) Hash() (Hash, error) {
	txJson, err := t.Encode()
	if err != nil {
		return NoHash, err
	}

	return sha256.Sum256(txJson), nil
}

func (t SignedTx) IsAuthentic() (bool, error) {
	txHash, err := t.Tx.Hash()
	if err != nil {
		return false, err
	}

	recoveredPubKey, err := crypto.SigToPub(txHash[:], t.Sig)
	if err != nil {
		return false, err
	}

	recoveredPubKeyBytes := elliptic.Marshal(crypto.S256(), recoveredPubKey.X, recoveredPubKey.Y)
	recoveredPubKeyBytesHash := crypto.Keccak256(recoveredPubKeyBytes[1:])
	recoveredAccount := BytesToAddress(recoveredPubKeyBytesHash[12:])

	return recoveredAccount.Hex() == t.From.Hex(), nil
}
