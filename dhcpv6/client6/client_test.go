package client6

import (
	"net"
	"testing"
	"time"

	"github.com/insomniacslk/dhcp/dhcpv6"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
	c := NewClient()
	require.NotNil(t, c)
	require.Equal(t, DefaultReadTimeout, c.ReadTimeout)
	require.Equal(t, DefaultWriteTimeout, c.WriteTimeout)
}

// fakeServer listens on the IPv6 loopback and answers the first datagram it
// receives with reply. It returns the address it listens on.
func fakeServer(t *testing.T, reply []byte) *net.UDPAddr {
	t.Helper()
	conn, err := net.ListenUDP("udp6", &net.UDPAddr{IP: net.IPv6loopback})
	if err != nil {
		t.Skipf("cannot listen on the IPv6 loopback: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	go func() {
		buf := make([]byte, MaxUDPReceivedPacketSize)
		_, peer, err := conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		_, _ = conn.WriteToUDP(reply, peer)
	}()
	return conn.LocalAddr().(*net.UDPAddr)
}

func relayReply(t *testing.T, inner *dhcpv6.Message) []byte {
	t.Helper()
	relay, err := dhcpv6.EncapsulateRelay(inner, dhcpv6.MessageTypeRelayReply, net.IPv6zero, net.IPv6loopback)
	require.NoError(t, err)
	return relay.ToBytes()
}

// A Relay-Reply whose inner message belongs to another transaction is not an
// answer to the message we sent, and must not be handed to the caller.
func TestSendReceiveRelayWrongTransactionID(t *testing.T) {
	solicit, err := dhcpv6.NewSolicit(net.HardwareAddr{1, 2, 3, 4, 5, 6})
	require.NoError(t, err)
	solicit.TransactionID = dhcpv6.TransactionID{0x00, 0x00, 0x01}

	advertise, err := dhcpv6.NewMessage()
	require.NoError(t, err)
	advertise.MessageType = dhcpv6.MessageTypeAdvertise
	advertise.TransactionID = dhcpv6.TransactionID{0xde, 0xad, 0xbe}

	c := NewClient()
	c.ReadTimeout = 200 * time.Millisecond
	c.LocalAddr = &net.UDPAddr{IP: net.IPv6loopback}
	c.RemoteAddr = fakeServer(t, relayReply(t, advertise))
	c.SimulateRelay = true

	_, err = c.sendReceive("", solicit, dhcpv6.MessageTypeNone)
	require.Error(t, err)
}

// A Relay-Reply carrying an answer to the message we sent is accepted.
func TestSendReceiveRelay(t *testing.T) {
	solicit, err := dhcpv6.NewSolicit(net.HardwareAddr{1, 2, 3, 4, 5, 6})
	require.NoError(t, err)
	advertise, err := dhcpv6.NewAdvertiseFromSolicit(solicit)
	require.NoError(t, err)

	c := NewClient()
	c.ReadTimeout = 2 * time.Second
	c.LocalAddr = &net.UDPAddr{IP: net.IPv6loopback}
	c.RemoteAddr = fakeServer(t, relayReply(t, advertise))
	c.SimulateRelay = true

	reply, err := c.sendReceive("", solicit, dhcpv6.MessageTypeNone)
	require.NoError(t, err)
	xid, err := dhcpv6.GetTransactionID(reply)
	require.NoError(t, err)
	require.Equal(t, solicit.TransactionID, xid)
}
