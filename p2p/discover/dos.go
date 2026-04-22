// Public helpers used by the devp2p tool to drive discovery-layer DoS
// probes/floods. These expose raw "fire-and-forget" sends that skip the
// normal request/response matching, so a caller can spam packets as fast
// as the kernel will let the UDP socket write them.
package discover

import (
	crand "crypto/rand"
	"time"

	"github.com/ethereum/go-ethereum/p2p/discover/v4wire"
	"github.com/ethereum/go-ethereum/p2p/discover/v5wire"
	"github.com/ethereum/go-ethereum/p2p/enode"
)

// ---------- v4 blocking probes (used by *-single variants) ----------

// FindnodeRandom sends a v4 FINDNODE for a random target and waits for the
// neighbours response.
func (t *UDPv4) FindnodeRandom(n *enode.Node) ([]*enode.Node, error) {
	addr, ok := n.UDPEndpoint()
	if !ok {
		return nil, errNoUDPEndpoint
	}
	var target v4wire.Pubkey
	crand.Read(target[:])
	return t.findnode(n.ID(), addr, target)
}

// ---------- v4 raw send (fire-and-forget) ----------

// SendPingRaw encodes and sends a PING packet without waiting for PONG.
func (t *UDPv4) SendPingRaw(n *enode.Node) error {
	addr, ok := n.UDPEndpoint()
	if !ok {
		return errNoUDPEndpoint
	}
	_, err := t.send(addr, n.ID(), t.makePing(addr))
	return err
}

// SendFindnodeRaw encodes and sends a FINDNODE for a random target without
// waiting for the NEIGHBORS response.
func (t *UDPv4) SendFindnodeRaw(n *enode.Node) error {
	addr, ok := n.UDPEndpoint()
	if !ok {
		return errNoUDPEndpoint
	}
	var target v4wire.Pubkey
	crand.Read(target[:])
	_, err := t.send(addr, n.ID(), &v4wire.Findnode{
		Target:     target,
		Expiration: uint64(time.Now().Add(expiration).Unix()),
	})
	return err
}

// SendENRRequestRaw encodes and sends an ENRREQUEST without waiting for
// the response.
func (t *UDPv4) SendENRRequestRaw(n *enode.Node) error {
	addr, ok := n.UDPEndpoint()
	if !ok {
		return errNoUDPEndpoint
	}
	_, err := t.send(addr, n.ID(), &v4wire.ENRRequest{
		Expiration: uint64(time.Now().Add(expiration).Unix()),
	})
	return err
}

// ---------- v5 raw send (fire-and-forget) ----------
//
// All v5 sends are enqueued onto the existing dispatch goroutine's send
// channel so codec state stays single-threaded; the call blocks only long
// enough for the dispatcher to pick the packet up and hand it to the
// kernel, which is the fastest safe way to spam.

// SendPingRaw enqueues a v5 PING for delivery without waiting for PONG.
func (t *UDPv5) SendPingRaw(n *enode.Node) error {
	addr, ok := n.UDPEndpoint()
	if !ok {
		return errNoUDPEndpoint
	}
	t.sendFromAnotherThread(n.ID(), addr, &v5wire.Ping{
		ReqID:  randReqID(),
		ENRSeq: t.localNode.Node().Seq(),
	})
	return nil
}

// SendFindnodeRaw enqueues a v5 FINDNODE for delivery without waiting for
// NODES responses.
func (t *UDPv5) SendFindnodeRaw(n *enode.Node) error {
	addr, ok := n.UDPEndpoint()
	if !ok {
		return errNoUDPEndpoint
	}
	t.sendFromAnotherThread(n.ID(), addr, &v5wire.Findnode{
		ReqID:     randReqID(),
		Distances: []uint{256},
	})
	return nil
}

// SendTalkRequestRaw enqueues a v5 TALKREQUEST for delivery without
// waiting for TALKRESPONSE.
func (t *UDPv5) SendTalkRequestRaw(n *enode.Node, protocol string, message []byte) error {
	addr, ok := n.UDPEndpoint()
	if !ok {
		return errNoUDPEndpoint
	}
	t.sendFromAnotherThread(n.ID(), addr, &v5wire.TalkRequest{
		ReqID:    randReqID(),
		Protocol: protocol,
		Message:  message,
	})
	return nil
}

func randReqID() []byte {
	b := make([]byte, 8)
	crand.Read(b)
	return b
}
