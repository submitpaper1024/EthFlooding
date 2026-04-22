package eth

import (
	"fmt"
	"math/big"
	"math/rand"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

// TestDoSPacketSize measures the largest pre-generate count for each
// size-limited DoS packet under each client's inbound message cap.
// Run with: go test -run TestDoSPacketSize -v ./eth/protocols/eth/
//
// Caps:
//   erigon: 10 * 1024 * 1024 = 10485760 bytes (sentry/eth handler softResponseLimit)
//   besu:   0xFFFFFF - 1     = 16777214 bytes (RlpxFrameConstants.LENGTH_MAX_MESSAGE_FRAME,
//                                              minus 1 byte for the message-id RLP that
//                                              shares the frame on geth's send side)
func TestDoSPacketSize(t *testing.T) {
	clientCaps := []struct {
		client string
		cap    int
	}{
		{"erigon", 10 * 1024 * 1024},
		{"besu", 0xFFFFFF - 1},
		{"geth", 10 * 1024 * 1024},
	}

	type spec struct {
		name    string
		upper   int
		build   func(n int) any
	}

	specs := []spec{
		{
			name:  "NewPooledTransactionHashes",
			upper: 600000,
			build: func(n int) any {
				r := rand.New(rand.NewSource(1))
				hashes := make([]common.Hash, n)
				typesB := make([]byte, n)
				sizes := make([]uint32, n)
				for i := 0; i < n; i++ {
					hashes[i] = common.BytesToHash([]byte{byte(r.Intn(256))})
					typesB[i] = 0
					sizes[i] = uint32(100 + r.Intn(1000))
				}
				return &NewPooledTransactionHashesPacket{
					Types:  typesB,
					Sizes:  sizes,
					Hashes: hashes,
				}
			},
		},
		{
			name:  "NewBlockHashes",
			upper: 600000,
			build: func(n int) any {
				r := rand.New(rand.NewSource(1))
				announcement := make(NewBlockHashesPacket, 0, n)
				for i := 0; i < n; i++ {
					announcement = append(announcement, struct {
						Hash   common.Hash
						Number uint64
					}{
						Hash:   common.HexToHash(fmt.Sprintf("0x%064x", r.Int63())),
						Number: uint64(i + 1000000),
					})
				}
				return announcement
			},
		},
		{
			name:  "Transactions",
			upper: 200000,
			build: func(n int) any {
				r := rand.New(rand.NewSource(1))
				txs := make(types.Transactions, n)
				for i := 0; i < n; i++ {
					var to common.Address
					r.Read(to[:])
					var rBytes, sBytes [32]byte
					r.Read(rBytes[:])
					r.Read(sBytes[:])
					rBytes[0] &= 0x7f
					sBytes[0] &= 0x7f
					txs[i] = types.NewTx(&types.LegacyTx{
						Nonce:    uint64(r.Int63()),
						GasPrice: big.NewInt(1e9),
						Gas:      21000,
						To:       &to,
						Value:    big.NewInt(0),
						Data:     nil,
						V:        big.NewInt(27),
						R:        new(big.Int).SetBytes(rBytes[:]),
						S:        new(big.Int).SetBytes(sBytes[:]),
					})
				}
				return txs
			},
		},
		{
			name:  "PooledTransactions",
			upper: 200000,
			build: func(n int) any {
				r := rand.New(rand.NewSource(1))
				txsRLP := make([]rlp.RawValue, n)
				for i := 0; i < n; i++ {
					var to common.Address
					r.Read(to[:])
					var rBytes, sBytes [32]byte
					r.Read(rBytes[:])
					r.Read(sBytes[:])
					rBytes[0] &= 0x7f
					sBytes[0] &= 0x7f
					tx := types.NewTx(&types.LegacyTx{
						Nonce:    uint64(r.Int63()),
						GasPrice: big.NewInt(1e9),
						Gas:      21000,
						To:       &to,
						Value:    big.NewInt(0),
						Data:     nil,
						V:        big.NewInt(27),
						R:        new(big.Int).SetBytes(rBytes[:]),
						S:        new(big.Int).SetBytes(sBytes[:]),
					})
					encoded, err := rlp.EncodeToBytes(tx)
					if err != nil {
						t.Fatal(err)
					}
					txsRLP[i] = encoded
				}
				return &PooledTransactionsRLPPacket{
					RequestId:                     42,
					PooledTransactionsRLPResponse: txsRLP,
				}
			},
		},
		{
			name:  "BlockHeaders",
			upper: 40000,
			build: func(n int) any {
				r := rand.New(rand.NewSource(1))
				headersRLP := make([]rlp.RawValue, n)
				for i := 0; i < n; i++ {
					header := &types.Header{
						ParentHash: common.HexToHash(fmt.Sprintf("0x%064x", r.Int63())),
						Root:       common.HexToHash(fmt.Sprintf("0x%064x", r.Int63())),
						Difficulty: big.NewInt(0),
						Number:     big.NewInt(int64(i + 1000000)),
						GasLimit:   30000000,
						GasUsed:    0,
						Time:       1700000000,
						Extra:      []byte{},
					}
					encoded, err := rlp.EncodeToBytes(header)
					if err != nil {
						t.Fatal(err)
					}
					headersRLP[i] = encoded
				}
				return &BlockHeadersRLPPacket{
					RequestId:               42,
					BlockHeadersRLPResponse: headersRLP,
				}
			},
		},
		{
			name:  "BlockBodies",
			upper: 200000,
			build: func(n int) any {
				type dosBody struct {
					Txs    []*types.Transaction
					Uncles []*types.Header
				}
				r := rand.New(rand.NewSource(1))
				bodiesRLP := make([]rlp.RawValue, n)
				for i := 0; i < n; i++ {
					var to common.Address
					r.Read(to[:])
					var rBytes, sBytes [32]byte
					r.Read(rBytes[:])
					r.Read(sBytes[:])
					rBytes[0] &= 0x7f
					sBytes[0] &= 0x7f
					tx := types.NewTx(&types.LegacyTx{
						Nonce:    uint64(r.Int63()),
						GasPrice: big.NewInt(1e9),
						Gas:      21000,
						To:       &to,
						Value:    big.NewInt(0),
						V:        big.NewInt(27),
						R:        new(big.Int).SetBytes(rBytes[:]),
						S:        new(big.Int).SetBytes(sBytes[:]),
					})
					body := dosBody{Txs: []*types.Transaction{tx}}
					encoded, err := rlp.EncodeToBytes(&body)
					if err != nil {
						t.Fatal(err)
					}
					bodiesRLP[i] = encoded
				}
				return &BlockBodiesRLPPacket{
					RequestId:              42,
					BlockBodiesRLPResponse: bodiesRLP,
				}
			},
		},
		{
			name:  "GetPooledTransactionsRequest",
			upper: 400000,
			build: func(n int) any {
				r := rand.New(rand.NewSource(1))
				hashes := make(GetPooledTransactionsRequest, n)
				for i := 0; i < n; i++ {
					hashes[i] = common.HexToHash(fmt.Sprintf("0x%064x", r.Int63()))
				}
				return &GetPooledTransactionsPacket{
					RequestId:                    42,
					GetPooledTransactionsRequest: hashes,
				}
			},
		},
		{
			name:  "GetBlockBodiesRequest",
			upper: 400000,
			build: func(n int) any {
				r := rand.New(rand.NewSource(1))
				hashes := make(GetBlockBodiesRequest, n)
				for i := 0; i < n; i++ {
					hashes[i] = common.HexToHash(fmt.Sprintf("0x%064x", r.Int63()))
				}
				return &GetBlockBodiesPacket{
					RequestId:             42,
					GetBlockBodiesRequest: hashes,
				}
			},
		},
		{
			name:  "GetReceiptsRequest",
			upper: 400000,
			build: func(n int) any {
				r := rand.New(rand.NewSource(1))
				hashes := make(GetReceiptsRequest, n)
				for i := 0; i < n; i++ {
					hashes[i] = common.HexToHash(fmt.Sprintf("0x%064x", r.Int63()))
				}
				return &GetReceiptsPacket{
					RequestId:          42,
					GetReceiptsRequest: hashes,
				}
			},
		},
		{
			name:  "Receipts",
			upper: 2200000,
			build: func(n int) any {
				var receipts rlp.RawList[*ReceiptList]
				for i := 0; i < n; i++ {
					rl := NewReceiptList([]*types.Receipt{
						{Status: 1, CumulativeGasUsed: 21000},
					})
					receipts.Append(rl)
				}
				return &ReceiptsPacket{
					RequestId: 42,
					List:      receipts,
				}
			},
		},
	}

	for _, cc := range clientCaps {
		t.Logf("=== %s (cap = %d bytes) ===", cc.client, cc.cap)
		for _, s := range specs {
			hi := s.upper
			for encodedLen(t, s.build(hi)) <= cc.cap {
				hi *= 2
				if hi > 30_000_000 {
					t.Fatalf("%s/%s: could not find upper bound", cc.client, s.name)
				}
			}
			lo := 1
			for lo < hi {
				mid := (lo + hi + 1) / 2
				if encodedLen(t, s.build(mid)) <= cc.cap {
					lo = mid
				} else {
					hi = mid - 1
				}
			}
			finalSize := encodedLen(t, s.build(lo))
			nextSize := encodedLen(t, s.build(lo+1))
			t.Logf("%-8s %-30s max_count=%8d  size@max=%10d  size@max+1=%10d  cap=%d",
				cc.client, s.name, lo, finalSize, nextSize, cc.cap)
		}
	}
}

func encodedLen(t *testing.T, v any) int {
	t.Helper()
	b, err := rlp.EncodeToBytes(v)
	if err != nil {
		t.Fatal(err)
	}
	return len(b)
}
