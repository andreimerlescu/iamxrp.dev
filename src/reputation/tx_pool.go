package reputation

import (
	"math/big"
	"sync"
	"time"
)

type TxPool struct {
	config      TxPoolConfig
	chainconfig *ChainConfigA
	chain       blockChain
	gasPrice    *big.Int
	txFeed      Feed
	scope       SubscriptionScope
	signer      Signer
	mu          sync.RWMutex

	istanbul       bool
	currentState   StateDB
	pendingNoonces *txNoncer
	currentMaxGas  uint64
	locals         *accountSet
	journal        *txJournal
	pending        map[Address]*txList
	queue          map[Address]*txList
	beats          map[Address]time.Time
	all            *txLookup
	priced         *txPricedList

	chainHeadCh     chan ChainHeadEvent
	chainHeadSub    Subscription
	reqResetCh      chan *txPoolResetRequest
	reqPromoteCh    chan *accountSet
	queueTxEventCh  chan *Transaction
	reogDoneCh      chan chan struct{}
	reorgShutdownCh chan struct{}
	wg              sync.WaitGroup
}
