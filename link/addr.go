package link

import (
	"errors"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"syscall"
)

// Private tells whether an address is in a home network: loopback, the private IPv4 ranges (RFC 1918),
// link-local, and IPv6 unique local addresses. The shared range of carrier networks (RFC 6598, used by
// some VPNs) is not private here.
func Private(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsValid() && (ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast())
}

// ParseAddress reads a room address "host:port". host is an IP address or a name of letters, digits,
// dots and dashes; port is 1 to 65535. It returns the address in a form for a URL.
func ParseAddress(s string) (string, error) {
	if len(s) == 0 || len(s) > 260 {
		return "", errors.New("give the room address as name:port, for example 192.0.2.10:8116")
	}
	host, port, err := net.SplitHostPort(s)
	if err != nil {
		return "", errors.New("give the room address as name:port, for example 192.0.2.10:8116")
	}
	p, err := strconv.Atoi(port)
	if err != nil || p < 1 || p > 65535 || strconv.Itoa(p) != port {
		return "", errors.New("the port is a number from 1 to 65535")
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		ip = ip.Unmap()
		if ip.Zone() != "" {
			return "", errors.New("an address with a zone is not taken")
		}
		if !Private(ip) {
			return "", errors.New("the room must be in your home network")
		}
		return net.JoinHostPort(ip.String(), port), nil
	}
	if !validName(host) {
		return "", errors.New("the room name has letters, digits, dots and dashes only")
	}
	return net.JoinHostPort(strings.ToLower(host), port), nil
}

func validName(h string) bool {
	if len(h) == 0 || len(h) > 253 {
		return false
	}
	for _, label := range strings.Split(h, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-') {
				return false
			}
		}
	}
	return true
}

// privateOnly is a dialer Control: it refuses to connect to an address outside the home network,
// whatever a name resolved to.
func privateOnly(network, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || !Private(ip) {
		return errors.New("the room is not in a home network address range")
	}
	return nil
}
