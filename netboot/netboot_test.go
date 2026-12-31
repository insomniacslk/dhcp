package netboot

import (
	"net"
	"testing"

	"github.com/hugelgupf/socketpair"
	"github.com/insomniacslk/dhcp/dhcpv4"
	"github.com/insomniacslk/dhcp/dhcpv4/nclient4"
	"github.com/insomniacslk/dhcp/dhcpv4/server4"
	"github.com/stretchr/testify/require"
)

func TestRequestv4(t *testing.T) {
	clientConn, serverConn, err := socketpair.PacketSocketPair()
	require.NoError(t, err)

	received := make(chan *dhcpv4.DHCPv4, 2)
	handler := func(conn net.PacketConn, peer net.Addr, m *dhcpv4.DHCPv4) {
		received <- m
		msgType := dhcpv4.MessageTypeOffer
		if m.MessageType() == dhcpv4.MessageTypeRequest {
			msgType = dhcpv4.MessageTypeAck
		}
		reply, err := dhcpv4.NewReplyFromRequest(m,
			dhcpv4.WithMessageType(msgType),
			dhcpv4.WithYourIP(net.IPv4(192, 0, 2, 10)),
			dhcpv4.WithNetmask(net.CIDRMask(24, 32)),
			dhcpv4.WithLeaseTime(3600),
			dhcpv4.WithOption(dhcpv4.OptServerIdentifier(net.IPv4(192, 0, 2, 1))),
		)
		if err != nil {
			return
		}
		reply.BootFileName = "http://192.0.2.1/kernel"
		_, _ = conn.WriteTo(reply.ToBytes(), peer)
	}
	s, err := server4.NewServer("", nil, handler, server4.WithConn(
		nclient4.NewBroadcastUDPConn(serverConn, &net.UDPAddr{Port: nclient4.ServerPort})))
	require.NoError(t, err)
	defer s.Close()
	go func() { _ = s.Serve() }()

	client, err := nclient4.NewWithConn(
		nclient4.NewBroadcastUDPConn(clientConn, &net.UDPAddr{Port: nclient4.ClientPort}),
		net.HardwareAddr{0xa, 0xb, 0xc, 0xd, 0xe, 0xf})
	require.NoError(t, err)
	defer client.Close()

	conversation, err := requestv4(client, dhcpv4.WithNetboot, dhcpv4.WithUserClass("linuxboot", false))
	require.NoError(t, err)

	var types []dhcpv4.MessageType
	for _, m := range conversation {
		types = append(types, m.MessageType())
	}
	require.Equal(t, []dhcpv4.MessageType{
		dhcpv4.MessageTypeDiscover, dhcpv4.MessageTypeOffer, dhcpv4.MessageTypeRequest, dhcpv4.MessageTypeAck,
	}, types)
	// The returned Discover and Request are what the server received.
	for _, m := range []*dhcpv4.DHCPv4{conversation[0], conversation[2]} {
		require.Equal(t, (<-received).ToBytes(), m.ToBytes())
		require.True(t, m.IsOptionRequested(dhcpv4.OptionBootfileName))
		require.Equal(t, []string{"linuxboot"}, m.UserClass())
	}

	conf, err := ConversationToNetconfv4(conversation)
	require.NoError(t, err)
	require.Equal(t, "http://192.0.2.1/kernel", conf.BootfileURL)
}
