package dhcpv6

import (
	"testing"

	"github.com/insomniacslk/dhcp/iana"
	"github.com/insomniacslk/dhcp/rfc1035label"
	"github.com/stretchr/testify/require"
)

func TestIsNetboot(t *testing.T) {
	msg1 := Message{}
	require.False(t, msg1.IsNetboot())

	msg2 := Message{}
	msg2.AddOption(OptRequestedOption(OptionBootfileURL))
	require.True(t, msg2.IsNetboot())

	msg3 := Message{}
	optbf := OptBootFileURL("")
	msg3.AddOption(optbf)
	require.True(t, msg3.IsNetboot())
}

func TestIsOptionRequested(t *testing.T) {
	msg1 := Message{}
	require.False(t, msg1.IsOptionRequested(OptionDNSRecursiveNameServer))

	msg2 := Message{}
	msg2.AddOption(OptRequestedOption(OptionDNSRecursiveNameServer))
	require.True(t, msg2.IsOptionRequested(OptionDNSRecursiveNameServer))
}

func TestSummaryEscapesUntrustedText(t *testing.T) {
	msg := Message{MessageType: MessageTypeSolicit}
	msg.AddOption(OptClientID(&DUIDEN{EnterpriseNumber: 1, EnterpriseIdentifier: []byte("a\nb")}))
	msg.AddOption(&OptUserClass{UserClasses: [][]byte{[]byte("c\nd")}})
	msg.AddOption(&OptVendorClass{EnterpriseNumber: 2, Data: [][]byte{[]byte("e\nf")}})
	msg.AddOption(OptBootFileURL("tftp://\x1b[2J/evil"))
	msg.AddOption(OptBootFileParam("g\nh"))
	msg.AddOption(&OptStatusCode{StatusCode: iana.StatusSuccess, StatusMessage: "i\nj"})
	msg.AddOption(OptDomainSearchList(&rfc1035label.Labels{Labels: []string{"k\nl"}}))

	summary := msg.Summary()
	require.NotContains(t, summary, "\x1b")
	require.Contains(t, summary, `EnterpriseIdentifier="a\nb"`)
	require.Contains(t, summary, `User Class: ["c\nd"]`)
	require.Contains(t, summary, `Data=["e\nf"]`)
	require.Contains(t, summary, `Boot File URL: "tftp://\x1b[2J/evil"`)
	require.Contains(t, summary, `Boot File Parameters: ["g\nh"]`)
	require.Contains(t, summary, `Message="i\nj"`)
	require.Contains(t, summary, `Domain Search List: ["k\nl"]`)
}
