package sub

import (
	"encoding/base64"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hurried9326/mcui/internal/master/db"
	"github.com/hurried9326/mcui/internal/master/model"
	"github.com/hurried9326/mcui/pkg/proto"
)

func TestTsubasaShare(t *testing.T) {
	ib := model.Inbound{Port: 15300, Settings: `{"portEnd":15309}`}
	const password = `p:@/?#+%"\`
	link, config := buildTsubasaShare(ib, password, "10.9.0.7", "[2001:db8::5]", "测试 #1", "v310.30")
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	if u.Query().Has("ip") || u.Scheme != "tsubasa" || u.Host != "[2001:db8::5]:15300" || u.User.Username() != password ||
		u.Query().Get("transport") != "udp" || u.Query().Get("obfs") != "tls" || u.Fragment != "测试 #1" {
		t.Fatalf("unexpected share link %q", link)
	}
	for _, want := range []string{
		`password = "p:@/?#+%\"\\"`, `exits = ["main=[2001:db8::5]:15300"]`, `active = "main"`,
		`transport = "udp"`, `tun-addr = "10.9.0.7/24"`, "[fec]\nenabled = true\nharq = true",
		"[obfs]\nenabled = true\nprefix = \"tls\"", "[streams]\ntcp = true",
	} {
		if !strings.Contains(config, want) {
			t.Fatalf("missing %q in %s", want, config)
		}
	}
	for _, ip := range []string{"", "10.9.0.1", "10.9.0.255", "10.0.1.5"} {
		if link, config := buildTsubasaShare(ib, password, ip, "example.com", "node", ""); link != "" || config != "" {
			t.Errorf("exported invalid binding %q", ip)
		}
	}
}

func TestTsubasaDualStackProfile(t *testing.T) {
	ib := model.Inbound{Port: 15300, Settings: `{"tunAddr6":"fd09::1/64"}`}
	link, config := buildTsubasaShare(ib, "secret", "10.9.0.7", "node.example", "node", "v310.34")
	u, err := url.Parse(link)
	if err != nil || u.Query().Get("ip") != "10.9.0.7/24" {
		t.Fatal(link, err)
	}
	if !strings.Contains(config, `tun-addr = "10.9.0.7/24,fd09::7/64"`) || !strings.Contains(config, "[route]\nipv6 = \"tunnel\"") {
		t.Fatal(config)
	}
}

func TestTsubasaClientProfile(t *testing.T) {
	ib := model.Inbound{Port: 15300, Settings: `{"idle":"3m","fecGen":32,"fecMin":2,"fecTarget":0.002,"paths":4,"streamsUdp":true,"look":"quic","lookName":"www.example.org","obfs":false}`}
	link, config := buildTsubasaShare(ib, "secret", "10.9.0.7", "node.example", "node", "v312.25")
	u, err := url.Parse(link)
	if err != nil || u.Query().Get("look") != "quic" || u.Query().Get("sni") != "www.example.org" || u.Query().Has("obfs") || u.Query().Get("ip") != "10.9.0.7/24" {
		t.Fatal(link, err)
	}
	for _, want := range []string{
		"paths = 4\nlook = \"quic\"\nlook-name = \"www.example.org\"\n\n[fec]",
		"gen = 32\nmin = 2\ntarget = 0.002", "[obfs]\nenabled = false", "[streams]\ntcp = true\nudp = true",
	} {
		if !strings.Contains(config, want) || strings.Contains(config, "idle") {
			t.Fatalf("bad profile, expected %q: %s", want, config)
		}
	}
	if link, config := buildTsubasaShare(ib, "secret", "10.9.0.7", "node.example", "node", "v310.34"); link != "" || config != "" {
		t.Fatal("exported unsupported client settings")
	}
}

func TestTsubasaMixedSubscription(t *testing.T) {
	gdb, err := db.Open(filepath.Join(t.TempDir(), "sub.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB, _ := gdb.DB(); _ = sqlDB.Close() })
	create := func(value any) {
		t.Helper()
		if err := gdb.Create(value).Error; err != nil {
			t.Fatal(err)
		}
	}
	node := model.Node{Name: "origin", PublicHost: "origin.example.com", Enabled: true}
	create(&node)
	create(&model.NodeCore{NodeID: node.ID, CoreType: proto.CoreTsubasa, Installed: true, InstalledVersion: "v312.25", DesiredVersion: "v310.29"})
	cl := model.Client{Email: "alice@example.com", Enable: true, UUID: "alice-uuid", SubID: "alice", Password: "alice-secret"}
	create(&cl)
	xray := model.Inbound{NodeID: node.ID, Tag: "xray", CoreType: proto.CoreXray, Protocol: proto.ProtocolVLESS, Port: 443, Enable: true}
	create(&xray)
	create(&model.ClientInbound{ClientID: cl.ID, InboundID: xray.ID})
	ib := model.Inbound{
		NodeID: node.ID, Tag: "tsubasa", CoreType: proto.CoreTsubasa, Protocol: proto.ProtocolTsubasa, Port: 15300, Enable: true,
		Settings: `{"tunAddr":"10.0.5.1/28","portEnd":15310,"obfs":false,"fec":false,"streams":false}`,
	}
	create(&ib)
	create(&model.ClientInbound{ClientID: cl.ID, InboundID: ib.ID, TunnelIP: "10.0.5.6"})
	create(&model.InboundHostRule{InboundID: ib.ID, Enable: true, Remark: "Edge", Address: "edge.example.com,[2001:db8::3]:23456", Port: 19999})
	create(&model.InboundHostRule{InboundID: ib.ID, Enable: true, Address: "hidden.example.com", ExcludeSubTypes: "raw"})

	bundle, err := NewService(gdb).BuildBySubID(cl.SubID)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := base64.StdEncoding.DecodeString(bundle.RawB64)
	if err != nil || string(decoded) != strings.Join(bundle.Links, "\n") || len(bundle.Links) != 3 || len(bundle.LinkItems) != 3 || !strings.HasPrefix(bundle.Links[0], "vless://") {
		t.Fatalf("unexpected mixed subscription: %s (%v)", decoded, err)
	}
	for i, host := range []string{"edge.example.com:19999", "[2001:db8::3]:23456"} {
		item := bundle.LinkItems[i+1]
		u, err := url.Parse(bundle.Links[i+1])
		if err != nil || u.Host != host || u.Query().Get("ip") != "10.0.5.6/28" || u.Scheme != "tsubasa" || u.User.Username() != cl.Password || u.Query().Get("obfs") != "none" || item.ClashConfig != "" {
			t.Fatalf("unexpected host rule link: %s (%v)", item.Link, err)
		}
		for _, want := range []string{`exits = ["main=` + host + `"]`, `tun-addr = "10.0.5.6/28"`, "[fec]\nenabled = false\nharq = false", "[obfs]\nenabled = false", "[streams]\ntcp = false"} {
			if !strings.Contains(item.YamabikoConfig, want) {
				t.Fatalf("missing %q in %s", want, item.YamabikoConfig)
			}
		}
	}
	clash := BuildClashYAML(bundle, nil)
	singbox, err := BuildSingboxConfig(bundle, nil)
	if err != nil || !strings.Contains(clash, "type: vless") || strings.Contains(clash+string(singbox), cl.Password) || strings.Contains(clash+string(singbox), "Edge") {
		t.Fatalf("unexpected Clash/sing-box output: %s / %s (%v)", clash, singbox, err)
	}
	info := BuildSubscriptionInfo(bundle, "", "/sub", "")
	page, err := RenderSubscriptionHTML(info)
	if err != nil || info.Nodes[1].YamabikoConfig != bundle.LinkItems[1].YamabikoConfig || strings.Count(string(page), "复制 Yamabiko TOML") != 2 {
		t.Fatalf("missing per-node Yamabiko export: %v", err)
	}
}
