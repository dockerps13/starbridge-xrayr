package controller

import (
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/XrayR-project/XrayR/api"
	"github.com/xtls/xray-core/app/proxyman"
	"github.com/xtls/xray-core/proxy/vless"
)

func TestBuildVlessTCPRealityVision(t *testing.T) {
	nodeInfo := &api.NodeInfo{
		NodeType:          "Vless",
		NodeID:            1,
		Port:              443,
		TransportProtocol: "tcp",
		EnableTLS:         true,
		TLSType:           "reality",
		EnableVless:       true,
		VlessFlow:         "xtls-rprx-vision",
	}
	config := &Config{
		EnableREALITY: true,
		REALITYConfigs: &REALITYConfig{
			Dest:        "www.cloudflare.com:443",
			ServerNames: []string{"www.cloudflare.com"},
			PrivateKey:  "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY",
			ShortIds:    []string{"0123456789abcdef"},
		},
	}

	inbound, err := InboundBuilder(config, nodeInfo, "test_reality")
	if err != nil {
		t.Fatal(err)
	}

	rawReceiver, err := inbound.ReceiverSettings.GetInstance()
	if err != nil {
		t.Fatal(err)
	}
	receiver := rawReceiver.(*proxyman.ReceiverConfig)
	stream := receiver.GetStreamSettings()
	security := stream.GetSecurityType()
	if security == "xray.transport.internet.reality.Config" {
		security = "reality"
	}
	t.Logf("NodeType=%s EnableVless=%t network=%s security=%s", nodeInfo.NodeType, nodeInfo.EnableVless, stream.GetProtocolName(), security)
	if stream.GetSecurityType() != "xray.transport.internet.reality.Config" {
		t.Fatalf("generated inbound security is not reality: %s", stream.GetSecurityType())
	}
	if len(stream.GetSecuritySettings()) == 0 ||
		stream.GetSecuritySettings()[0].Type != "xray.transport.internet.reality.Config" {
		t.Fatalf("generated inbound does not contain realitySettings: %#v", stream.GetSecuritySettings())
	}
	t.Logf("realitySettings=%t", true)

	c := &Controller{
		nodeInfo: nodeInfo,
		Tag:      "test_reality",
	}
	users := c.buildVlessUser(&[]api.UserInfo{{
		UID:   1,
		Email: "user@example.com",
		UUID:  "00000000-0000-0000-0000-000000000001",
	}})
	rawAccount, err := users[0].Account.GetInstance()
	if err != nil {
		t.Fatal(err)
	}
	account := rawAccount.(*vless.Account)
	t.Logf("flow=%s", account.Flow)
	if account.Flow != "xtls-rprx-vision" {
		userJSON, _ := protojson.Marshal(account)
		t.Fatalf("generated vless client does not contain vision flow: %s", string(userJSON))
	}
}

func TestRealityTrafficStatsConfigDefaultsToEnabled(t *testing.T) {
	c := &Controller{config: &Config{}}
	if !c.realityTrafficStatsEnabled() {
		t.Fatal("expected Reality traffic stats to be enabled by default")
	}

	disabled := false
	c.config.RealityTrafficStats = &disabled
	if c.realityTrafficStatsEnabled() {
		t.Fatal("expected RealityTrafficStats=false to disable Reality user stats")
	}

	enabled := true
	c.config.RealityTrafficStats = nil
	c.config.EnableRealityStats = &enabled
	if !c.realityTrafficStatsEnabled() {
		t.Fatal("expected EnableRealityStats=true to enable Reality user stats")
	}
}
