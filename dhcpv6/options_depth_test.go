package dhcpv6

import (
	"encoding/binary"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func wrapOption(code OptionCode, payload []byte) []byte {
	out := make([]byte, 4+len(payload))
	binary.BigEndian.PutUint16(out[0:2], uint16(code))
	binary.BigEndian.PutUint16(out[2:4], uint16(len(payload)))
	copy(out[4:], payload)
	return out
}

func nested4RDMessage(depth int) []byte {
	payload := []byte{}
	for i := 0; i < depth; i++ {
		payload = wrapOption(Option4RD, payload)
	}
	return append([]byte{byte(MessageTypeSolicit), 0, 0, 1}, payload...)
}

func nestedRelayMessage(depth int) []byte {
	// Innermost plain message.
	msg := []byte{byte(MessageTypeSolicit), 0, 0, 1}
	for i := 0; i < depth; i++ {
		relay := []byte{byte(MessageTypeRelayForward), 0}
		relay = append(relay, make([]byte, 32)...) // link-addr + peer-addr
		relay = append(relay, wrapOption(OptionRelayMsg, msg)...)
		msg = relay
	}
	return msg
}

func TestNestedContainerOptionsDepthLimit(t *testing.T) {
	// Shallow nesting still parses and summarises.
	m, err := MessageFromBytes(nested4RDMessage(8))
	require.NoError(t, err)
	require.NotEmpty(t, m.Summary())

	// Deeply nested container options are rejected instead of recursing
	// once per level (and making Summary copy the nested string at
	// every level).
	_, err = MessageFromBytes(nested4RDMessage(512))
	require.True(t, errors.Is(err, errOptionNestingTooDeep), "err=%v", err)

	_, err = FromBytes(nestedRelayMessage(512))
	require.True(t, errors.Is(err, errOptionNestingTooDeep), "err=%v", err)

	// A short relay chain still parses.
	_, err = FromBytes(nestedRelayMessage(4))
	require.NoError(t, err)
}
