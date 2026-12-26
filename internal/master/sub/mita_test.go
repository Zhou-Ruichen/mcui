package sub

import (
	"net/url"
	"strings"
	"testing"

	"github.com/hurried9326/mcui/internal/master/model"
	"github.com/hurried9326/mcui/pkg/proto"
)

func TestMieruShareLink(t *testing.T) {
	ib := model.Inbound{Protocol: proto.ProtocolMieru, Port: 1234, Settings: `{"portRange":"1000-1005","mtu":1400,"multiplexing":"MULTIPLEXING_HIGH","handshakeMode":"HANDSHAKE_NO_WAIT","clientTrafficPattern":"CCoQARoECAEQCiIY"}`, StreamSettings: `{"network":"udp"}`}
	cl := model.Client{Email: "alice@home", Password: "p:@/?#"}
	u, err := url.Parse(buildShareLink(ib, cl, "example.com", "", "测试"))
	if err != nil {
		t.Fatal(err)
	}
	pwd, _ := u.User.Password()
	if u.Scheme != "mierus" || u.User.Username() != cl.Email || pwd != cl.Password || u.Query().Get("port") != "1000-1005" || u.Query().Get("protocol") != "UDP" || u.Query().Get("multiplexing") != "MULTIPLEXING_HIGH" || u.Query().Get("traffic-pattern") != "CCoQARoECAEQCiIY" {
		t.Fatalf("unexpected URL %s", u.String())
	}

	clashCfg := buildClashConfig(ib, cl, "example.com", "", "测试")
	for _, want := range []string{
		"- name: '测试'",
		"type: mieru",
		"server: example.com",
		"port-range: '1000-1005'",
		"transport: UDP",
		"username: 'alice@home'",
		"password: 'p:@/?#'",
		"udp: true",
		"multiplexing: MULTIPLEXING_HIGH",
		"handshake-mode: HANDSHAKE_NO_WAIT",
		"traffic-pattern: 'CCoQARoECAEQCiIY'",
	} {
		if !strings.Contains(clashCfg, want) {
			t.Fatalf("Mieru Clash config missing %q:\n%s", want, clashCfg)
		}
	}
	entries, err := parseSubscriptionData([]byte("proxies:\n"+clashCfg), true)
	if err != nil || len(entries) != 1 {
		t.Fatalf("Mieru range import failed: %v", err)
	}
	fields := entries[0].Clash
	if fields["port-range"] != "1000-1005" || fields["multiplexing"] != "MULTIPLEXING_HIGH" ||
		fields["handshake-mode"] != "HANDSHAKE_NO_WAIT" || fields["traffic-pattern"] != "CCoQARoECAEQCiIY" {
		t.Fatal("lost Mieru transport settings")
	}
	if strings.Contains(clashCfg, "\n  port:") {
		t.Fatalf("Mieru Clash config should not emit port alongside port-range:\n%s", clashCfg)
	}
}
