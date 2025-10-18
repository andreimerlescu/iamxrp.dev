package reputation

import "time"

type TxPoolConfig struct {
	Locals       []Address
	NoLocals     bool
	Journal      string
	Rejournal    time.Duration
	PriceLimit   uint64
	PriceBump    uint64
	AccountSlots uint64
	GlobalSlots  uint64
	AccountQueue uint64
	GlobalQueue  uint64
	Lifetime     time.Duration
}

var DefaultTxPoolConfig = TxPoolConfig{
	Journal:      "transactions.rlp",
	Rejournal:    time.Hour,
	PriceLimit:   1,
	PriceBump:    10,
	AccountSlots: 16,
	GlobalSlots:  4096,
	AccountQueue: 64,
	GlobalQueue:  1024,
	Lifetime:     3 * time.Hour,
}
