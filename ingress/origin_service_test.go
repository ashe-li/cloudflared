package ingress

import (
	"net/url"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

// TestNewHTTPTransportNoAutoDecompress pins the transport half of noAutoDecompress. The
// Accept-Encoding fallback in RoundTrip means the stdlib Transport is never handed a request
// without an Accept-Encoding, so this wiring is not reachable through an end-to-end proxy test;
// asserting it here keeps the transport from silently going back to decoding on its own should
// a future origin service reach it by another route.
func TestNewHTTPTransportNoAutoDecompress(t *testing.T) {
	for _, noAutoDecompress := range []bool{false, true} {
		log := zerolog.Nop()
		transport, err := newHTTPTransport(&httpService{}, OriginRequestConfig{NoAutoDecompress: noAutoDecompress}, &log)
		require.NoError(t, err)
		require.Equal(t, noAutoDecompress, transport.DisableCompression)
	}
}

func TestAddPortIfMissing(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
	}{
		{"ssh://[::1]", "[::1]:22"},
		{"ssh://[::1]:38", "[::1]:38"},
		{"ssh://abc:38", "abc:38"},
		{"ssh://127.0.0.1:38", "127.0.0.1:38"},
		{"ssh://127.0.0.1", "127.0.0.1:22"},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			url1, _ := url.Parse(tc.input)
			addPortIfMissing(url1, 22)
			require.Equal(t, tc.expected, url1.Host)
		})
	}
}
