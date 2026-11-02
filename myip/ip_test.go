package myip

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLookupFallsBackToNextProvider(t *testing.T) {
	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer failing.Close()

	garbage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html>"))
	}))
	defer garbage.Close()

	ipv6 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("2a02:20b3:102:40::1\n"))
	}))
	defer ipv6.Close()

	loopback := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("127.0.0.1\n"))
	}))
	defer loopback.Close()

	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("185.4.114.12\n"))
	}))
	defer ok.Close()

	ip, err := lookup([]string{failing.URL, garbage.URL, ipv6.URL, loopback.URL, ok.URL})
	require.NoError(t, err)
	require.Equal(t, "185.4.114.12", ip.String())
}

func TestLookupAllFailed(t *testing.T) {
	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer failing.Close()

	_, err := lookup([]string{failing.URL, "http://127.0.0.1:1"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "all ip providers failed")
}

func TestProvidersLive(t *testing.T) {
	if testing.Short() {
		t.Skip("network test")
	}

	for _, url := range providers {
		t.Run(url, func(t *testing.T) {
			ip, err := lookup([]string{url})
			require.NoError(t, err)
			t.Log(ip)
		})
	}
}
