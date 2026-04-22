package eth

// EthDoSAPI exposes the internal *handler DoS experiment methods over
// JSON-RPC under the "eth" namespace (eth_pingDoS, eth_handshakeDoS, ...).
// Only the DoS methods are re-exported so we don't accidentally expose
// other handler internals.
type EthDoSAPI struct {
	h *handler
}

func NewEthDoSAPI(h *handler) *EthDoSAPI {
	return &EthDoSAPI{h: h}
}

// Base p2p layer
func (api *EthDoSAPI) PingDoS(id string) error      { return api.h.PingDoS(id) }
func (api *EthDoSAPI) HandshakeDoS(id string) error { return api.h.HandshakeDoS(id) }

// eth-protocol payloads without count
func (api *EthDoSAPI) StatusDoS(id string) error            { return api.h.StatusDoS(id) }
func (api *EthDoSAPI) NewBlockDoS(id string) error          { return api.h.NewBlockDoS(id) }
func (api *EthDoSAPI) BlockRangeUpdateDoS(id string) error  { return api.h.BlockRangeUpdateDoS(id) }

// eth-protocol payloads with count
func (api *EthDoSAPI) NewPooledTransactionHashesDoS(id string, count int) error {
	return api.h.NewPooledTransactionHashesDoS(id, count)
}
func (api *EthDoSAPI) NewBlockHashesDoS(id string, count int) error {
	return api.h.NewBlockHashesDoS(id, count)
}
func (api *EthDoSAPI) TransactionsDoS(id string, count int) error {
	return api.h.TransactionsDoS(id, count)
}
func (api *EthDoSAPI) PooledTransactionsDoS(id string, count int) error {
	return api.h.PooledTransactionsDoS(id, count)
}
func (api *EthDoSAPI) BlockHeadersDoS(id string, count int) error {
	return api.h.BlockHeadersDoS(id, count)
}
func (api *EthDoSAPI) RequestBlockHeaderDoS(id string, count int) error {
	return api.h.RequestBlockHeaderDoS(id, count)
}
func (api *EthDoSAPI) RequestBodiesDos(id string, count int) error {
	return api.h.RequestBodiesDos(id, count)
}
func (api *EthDoSAPI) BlockBodiesDoS(id string, count int) error {
	return api.h.BlockBodiesDoS(id, count)
}
func (api *EthDoSAPI) GetPooledTransactionsDoS(id string, count int) error {
	return api.h.GetPooledTransactionsDoS(id, count)
}
func (api *EthDoSAPI) RequestReceiptsDos(id string, count int) error {
	return api.h.RequestReceiptsDos(id, count)
}
func (api *EthDoSAPI) ReceiptsDoS(id string, count int) error {
	return api.h.ReceiptsDoS(id, count)
}

// StopDoS closes the shared StopRequest channel so long-running DoS
// loops that watch it can exit. Idempotent-ish: calling twice on the
// same channel would panic, so we only close a non-nil, non-closed one.
func (api *EthDoSAPI) StopDoS() error {
	if api.h.StopRequest == nil {
		return nil
	}
	select {
	case <-api.h.StopRequest:
		// already closed
	default:
		close(api.h.StopRequest)
	}
	return nil
}
