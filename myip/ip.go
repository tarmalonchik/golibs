package myip

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"
)

type Config struct {
	Debug bool `env:"DEBUG" envDefault:"false"`
}

var providers = []string{
	"https://ipv4-internet.yandex.net/api/v0/ip",
	"https://yandex.ru/internet/api/v0/ip",
}

const requestTimeout = 10 * time.Second

func My(config Config) netip.Addr {
	if config.Debug {
		return netip.MustParseAddr("72.56.232.186")
	}

	ip, err := lookup(providers)
	if err != nil {
		panic(err)
	}

	return ip
}

// lookup asks providers one by one and returns the first valid IPv4 address.
func lookup(urls []string) (netip.Addr, error) {
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	client := &http.Client{
		Timeout: requestTimeout,
		Transport: &http.Transport{
			// SelfIP is compared with IPv4 addresses, so dual-stack hosts must not resolve to IPv6
			DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
				return dialer.DialContext(ctx, "tcp4", addr)
			},
			TLSHandshakeTimeout: 5 * time.Second,
		},
	}

	var errs []error

	for _, url := range urls {
		ip, err := fetch(client, url)
		if err == nil {
			return ip, nil
		}
		errs = append(errs, fmt.Errorf("%s: %w", url, err))
	}

	return netip.Addr{}, fmt.Errorf("all ip providers failed: %w", errors.Join(errs...))
}

func fetch(client *http.Client, url string) (netip.Addr, error) {
	resp, err := client.Get(url)
	if err != nil {
		return netip.Addr{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return netip.Addr{}, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64))
	if err != nil {
		return netip.Addr{}, err
	}

	// yandex returns the address as a JSON string: "1.2.3.4"
	ip, err := netip.ParseAddr(strings.Trim(strings.TrimSpace(string(body)), `"`))
	if err != nil {
		return netip.Addr{}, err
	}

	if !ip.Is4() {
		return netip.Addr{}, fmt.Errorf("not an ipv4 address: %s", ip)
	}

	return ip, nil
}
