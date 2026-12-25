package domain

import (
	"net"
	"net/url"
	"strconv"
	"strings"
)

// WebURL is the address of a device's web page: "" when web access is off
// (empty scheme), otherwise scheme://host[:port] for a valid host.
func WebURL(host, scheme string, port *int) string {
	if scheme == "" {
		return ""
	}
	h := host
	switch {
	case port != nil:
		h = net.JoinHostPort(host, strconv.Itoa(*port))
	case strings.Contains(host, ":"): // IPv6
		h = "[" + host + "]"
	}
	return (&url.URL{Scheme: scheme, Host: h}).String()
}
