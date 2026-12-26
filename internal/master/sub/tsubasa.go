package sub

import (
	"fmt"
	"net"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/hurried9326/mcui/internal/master/model"
	"github.com/hurried9326/mcui/pkg/tsubasa"
)

// Yamabiko imports only a single host:port, not a port range. Use the first
// listening port or the public port substituted by the host rule.
func buildTsubasaShare(ib model.Inbound, password, tunnelIP, host, remark, version string) (string, string) {
	settings, err := tsubasa.Parse([]byte(ib.Settings))
	if err != nil || settings.ValidateVersion(version) != nil || tsubasa.ValidatePassword(password) != nil || !slices.Contains(settings.ClientIPs(), tunnelIP) {
		return "", ""
	}
	if host == "" || ib.Port < 1 || ib.Port > 65535 {
		return "", ""
	}
	server := net.JoinHostPort(strings.Trim(host, "[]"), strconv.Itoa(ib.Port))
	prefix := "none"
	if settings.Obfs {
		prefix = "tls"
	}
	cidr := settings.ClientCIDR(tunnelIP)
	query := url.Values{"transport": {"udp"}}
	if tsubasa.ParseRelease(version).LinkIP() {
		// Yamabiko 312.25 -init copies ip to tun-addr without setting
		// route.ipv6=tunnel, then rejects dual-stack CIDRs. Use the assigned
		// IPv4 for link bootstrap and keep the complete pair in the TOML.
		v4, _, _ := strings.Cut(cidr, ",")
		query.Set("ip", v4)
	}
	var profile strings.Builder
	fmt.Fprintf(&profile, `password = %s
exits = [%s]
active = "main"
transport = "udp"
tun-addr = %s
`, tsubasa.Quote(password), tsubasa.Quote("main="+server), tsubasa.Quote(cidr))
	if settings.Paths > 1 {
		fmt.Fprintf(&profile, "paths = %d\n", settings.Paths)
	}
	if settings.Look != "" {
		query.Set("look", settings.Look)
		query.Set("sni", settings.LookName)
		fmt.Fprintf(&profile, "look = %s\nlook-name = %s\n", tsubasa.Quote(settings.Look), tsubasa.Quote(settings.LookName))
	} else {
		query.Set("obfs", prefix)
	}
	link := url.URL{
		Scheme:   "tsubasa",
		User:     url.User(password),
		Host:     server,
		RawQuery: query.Encode(),
		Fragment: remark,
	}

	// Even links with an IP do not encode FEC, path count or streams.
	fmt.Fprintf(&profile, "\n[fec]\nenabled = %t\nharq = %t\n", settings.FEC, settings.FEC && settings.HARQ)
	if settings.FECGen != 0 {
		fmt.Fprintf(&profile, "gen = %d\n", settings.FECGen)
	}
	if settings.FECMin != 0 {
		fmt.Fprintf(&profile, "min = %d\n", settings.FECMin)
	}
	if settings.FECTarget != 0 {
		fmt.Fprintf(&profile, "target = %g\n", settings.FECTarget)
	}
	fmt.Fprintf(&profile, `
[obfs]
enabled = %t
prefix = %s

[streams]
tcp = %t
udp = %t
`, settings.Obfs, tsubasa.Quote(prefix), settings.Streams, settings.StreamsUDP)
	if settings.TunAddr6 != "" {
		profile.WriteString("\n[route]\nipv6 = \"tunnel\"\n")
	}
	return link.String(), profile.String()
}
