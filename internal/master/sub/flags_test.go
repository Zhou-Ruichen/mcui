package sub

import (
	"net/url"
	"testing"

	"github.com/hurried9326/mcui/internal/master/model"
)

func TestLocalFlagRegion(t *testing.T) {
	for _, tc := range []struct{ display, remark, asset, node, want string }{
		{"[IPv6] 香港 #2", "JP-01", `{"region":"DE"}`, "SG", "HK"},
		{"Relay", "SG_02", `{"region":"JP"}`, "香港", "SG"},
		{"Relay", "TLS", `{"region":" fi "}`, "香港", "FI"},
		{"Relay", "TLS", `{"region":"荷兰"}`, "香港", "NL"},
		{"Relay", "TLS", `{"provider":"JP"}`, "日本软银", "JP"},
		{"Relay", "TLS", `{"region":"Asia"}`, "edge", ""},
	} {
		if got := localFlagRegion(tc.display, tc.remark, model.Node{Name: tc.node, AssetJSON: tc.asset}); got != tc.want {
			t.Errorf("%+v: got %q", tc, got)
		}
	}
}

func TestRemoteAndExternalFlags(t *testing.T) {
	for _, tc := range []struct {
		id                 uint
		name, region, want string
	}{
		{0, "JP01", "", "🇯🇵 JP01"},
		{0, "🇯🇵 Tokyo", "", "🇯🇵 Tokyo"},
		{0, "Edge", "", "Edge"},
		{1, "东京", "SG", "🇸🇬 东京"},
		{2, "London", "", "🇬🇧 London"},
	} {
		entry := selectedEntry{remote: &model.RemoteEntry{Name: tc.name, Link: "trojan://x@example.org:443#" + url.PathEscape(tc.name)}, source: tc.name, externalID: tc.id, region: tc.region}
		bundle := SubscriptionBundle{}
		bundle.appendRemote(entry, 0, NewProfileNamer(model.SubscriptionOptions{AddFlag: true}), true, map[string]bool{})
		u, err := url.Parse(bundle.Links[0])
		if err != nil || u.Fragment != tc.want || bundle.LinkItems[0].InboundRemark != tc.want {
			t.Errorf("%+v: got %v, %v", tc, u, err)
		}
	}
}
