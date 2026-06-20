package ai

import (
	"fmt"
	"net"
	"net/url"
)

// ValidateOutboundURL impede SSRF: rejeita esquemas que não sejam HTTP(S),
// hosts vazios, e qualquer IP que resolva para faixas privadas, loopback,
// link-local ou multicast. Se allowedHosts não estiver vazio, atua como
// allow-list estrita — apenas domínios explicitamente permitidos passam.
func ValidateOutboundURL(rawURL string, allowedHosts map[string]struct{}) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid url: %w", err)
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return fmt.Errorf("scheme not allowed: %s", parsed.Scheme)
	}
	host := parsed.Hostname()
	if host == "" {
		return fmt.Errorf("empty host")
	}

	if len(allowedHosts) > 0 {
		if _, ok := allowedHosts[host]; !ok {
			return fmt.Errorf("host not in allow-list: %s", host)
		}
	}

	ips, err := net.LookupIP(host)
	if err != nil {
		return fmt.Errorf("could not resolve host: %w", err)
	}
	for _, ip := range ips {
		if isBlockedIP(ip) {
			return fmt.Errorf("host resolves to a blocked network range: %s", ip.String())
		}
	}
	return nil
}

func isBlockedIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() || ip.IsUnspecified() || ip.IsPrivate()
}
