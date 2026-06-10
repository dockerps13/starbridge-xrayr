package controller

import (
	"errors"
	"testing"
	"time"

	"github.com/xtls/xray-core/common"
	"github.com/xtls/xray-core/features/stats"

	"github.com/XrayR-project/XrayR/api"
)

type fakeCounter struct {
	value int64
}

func (c *fakeCounter) Value() int64 {
	return c.value
}

func (c *fakeCounter) Set(value int64) int64 {
	old := c.value
	c.value = value
	return old
}

func (c *fakeCounter) Add(value int64) int64 {
	old := c.value
	c.value += value
	return old
}

type fakeStatsManager struct {
	counters map[string]stats.Counter
}

func newFakeStatsManager() *fakeStatsManager {
	return &fakeStatsManager{counters: make(map[string]stats.Counter)}
}

func (m *fakeStatsManager) Type() interface{} {
	return stats.ManagerType()
}

func (m *fakeStatsManager) Start() error {
	return nil
}

func (m *fakeStatsManager) Close() error {
	return nil
}

func (m *fakeStatsManager) RegisterCounter(name string) (stats.Counter, error) {
	if name == "" {
		return nil, errors.New("empty counter name")
	}
	counter := &fakeCounter{}
	m.counters[name] = counter
	return counter, nil
}

func (m *fakeStatsManager) UnregisterCounter(name string) error {
	delete(m.counters, name)
	return nil
}

func (m *fakeStatsManager) GetCounter(name string) stats.Counter {
	return m.counters[name]
}

func (m *fakeStatsManager) RegisterChannel(string) (stats.Channel, error) {
	return nil, errors.New("not implemented")
}

func (m *fakeStatsManager) UnregisterChannel(string) error {
	return nil
}

func (m *fakeStatsManager) GetChannel(string) stats.Channel {
	return nil
}

type fakeTrafficAPI struct {
	reports [][]api.UserTraffic
}

func (a *fakeTrafficAPI) GetNodeInfo() (*api.NodeInfo, error) {
	return nil, errors.New("not implemented")
}

func (a *fakeTrafficAPI) GetUserList() (*[]api.UserInfo, error) {
	return nil, errors.New("not implemented")
}

func (a *fakeTrafficAPI) ReportNodeStatus(*api.NodeStatus) error {
	return nil
}

func (a *fakeTrafficAPI) ReportNodeOnlineUsers(*[]api.OnlineUser) error {
	return nil
}

func (a *fakeTrafficAPI) ReportUserTraffic(userTraffic *[]api.UserTraffic) error {
	report := append([]api.UserTraffic(nil), (*userTraffic)...)
	a.reports = append(a.reports, report)
	return nil
}

func (a *fakeTrafficAPI) Describe() api.ClientInfo {
	return api.ClientInfo{APIHost: "mock", NodeID: 1, NodeType: "Vless"}
}

func (a *fakeTrafficAPI) GetNodeRule() (*[]api.DetectRule, error) {
	return &[]api.DetectRule{}, nil
}

func (a *fakeTrafficAPI) ReportIllegal(*[]api.DetectResult) error {
	return nil
}

func (a *fakeTrafficAPI) Debug() {}

var _ stats.Manager = (*fakeStatsManager)(nil)
var _ common.Runnable = (*fakeStatsManager)(nil)
var _ api.API = (*fakeTrafficAPI)(nil)

func TestActiveTrafficReportOnlyPushesDeltas(t *testing.T) {
	manager := newFakeStatsManager()
	apiClient := &fakeTrafficAPI{}
	users := []api.UserInfo{{
		UID:   1001,
		Email: "user@example.com",
	}}
	c := &Controller{
		config: &Config{
			ListenIP: "0.0.0.0",
			TrafficReportConfig: &TrafficReportConfig{
				Enable:               true,
				ActiveReportInterval: 300,
				ActiveTimeout:        600,
				MinReportBytes:       16 * 1024 * 1024,
			},
			AutoSpeedLimitConfig: &AutoSpeedLimitConfig{},
		},
		clientInfo: apiClient.Describe(),
		apiClient:  apiClient,
		nodeInfo:   &api.NodeInfo{NodeType: "Vless", NodeID: 1, Port: 443},
		Tag:        "Vless_0.0.0.0_443",
		userList:   &users,
		stm:        manager,
		startAt:    time.Now().Add(-10 * time.Minute),
	}
	c.normalizeTrafficReportConfig()

	email := c.buildUserTag(&users[0])
	upCounter, _ := manager.RegisterCounter("user>>>" + email + ">>>traffic>>>uplink")
	downCounter, _ := manager.RegisterCounter("user>>>" + email + ">>>traffic>>>downlink")

	if err := c.trafficMonitor(); err != nil {
		t.Fatal(err)
	}
	if len(apiClient.reports) != 0 {
		t.Fatalf("expected no empty traffic report, got %d reports", len(apiClient.reports))
	}

	upCounter.Add(16 * 1024 * 1024)
	downCounter.Add(2048)
	if err := c.trafficMonitor(); err != nil {
		t.Fatal(err)
	}
	if len(apiClient.reports) != 1 {
		t.Fatalf("expected one active traffic report, got %d", len(apiClient.reports))
	}
	got := apiClient.reports[0][0]
	if got.UID != 1001 || got.Upload != 16*1024*1024 || got.Download != 2048 {
		t.Fatalf("unexpected traffic payload: %#v", got)
	}
	if upCounter.Value() != 0 || downCounter.Value() != 0 {
		t.Fatalf("expected counters reset after successful report, got uplink=%d downlink=%d", upCounter.Value(), downCounter.Value())
	}

	if err := c.trafficMonitor(); err != nil {
		t.Fatal(err)
	}
	if len(apiClient.reports) != 1 {
		t.Fatalf("expected no empty report after counters reset, got %d reports", len(apiClient.reports))
	}

	c.activeTrafficUsers[1001] = activeTrafficState{lastTrafficAt: time.Now().Add(-601 * time.Second), userTag: email}
	if err := c.trafficMonitor(); err != nil {
		t.Fatal(err)
	}
	if _, ok := c.activeTrafficUsers[1001]; ok {
		t.Fatal("expected inactive user to exit active traffic state")
	}
}

func TestActiveTrafficReportRespectsMinReportBytes(t *testing.T) {
	manager := newFakeStatsManager()
	apiClient := &fakeTrafficAPI{}
	users := []api.UserInfo{{
		UID:   1002,
		Email: "small@example.com",
	}}
	c := &Controller{
		config: &Config{
			ListenIP: "0.0.0.0",
			TrafficReportConfig: &TrafficReportConfig{
				Enable:               true,
				ActiveReportInterval: 300,
				ActiveTimeout:        600,
				MinReportBytes:       16 * 1024 * 1024,
			},
			AutoSpeedLimitConfig: &AutoSpeedLimitConfig{},
		},
		clientInfo: apiClient.Describe(),
		apiClient:  apiClient,
		nodeInfo:   &api.NodeInfo{NodeType: "Vless", NodeID: 1, Port: 443},
		Tag:        "Vless_0.0.0.0_443",
		userList:   &users,
		stm:        manager,
		startAt:    time.Now().Add(-10 * time.Minute),
	}
	c.normalizeTrafficReportConfig()

	email := c.buildUserTag(&users[0])
	upCounter, _ := manager.RegisterCounter("user>>>" + email + ">>>traffic>>>uplink")
	downCounter, _ := manager.RegisterCounter("user>>>" + email + ">>>traffic>>>downlink")
	upCounter.Add(8 * 1024 * 1024)
	downCounter.Add(1024)
	if err := c.trafficMonitor(); err != nil {
		t.Fatal(err)
	}
	if len(apiClient.reports) != 0 {
		t.Fatalf("expected traffic below MinReportBytes not to report, got %d reports", len(apiClient.reports))
	}
	if upCounter.Value() != 8*1024*1024 || downCounter.Value() != 1024 {
		t.Fatalf("expected small traffic to remain accumulated, got uplink=%d downlink=%d", upCounter.Value(), downCounter.Value())
	}

	upCounter.Add(8 * 1024 * 1024)
	downCounter.Add(2048)
	if err := c.trafficMonitor(); err != nil {
		t.Fatal(err)
	}
	if len(apiClient.reports) != 1 {
		t.Fatalf("expected accumulated traffic to report once it reaches MinReportBytes, got %d reports", len(apiClient.reports))
	}
	got := apiClient.reports[0][0]
	if got.Upload != 16*1024*1024 || got.Download != 3072 {
		t.Fatalf("unexpected accumulated traffic payload: %#v", got)
	}
}

func TestActiveTrafficReportAggregatesSameUID(t *testing.T) {
	manager := newFakeStatsManager()
	apiClient := &fakeTrafficAPI{}
	users := []api.UserInfo{
		{
			UID:   1003,
			Email: "device-a@example.com",
		},
		{
			UID:   1003,
			Email: "device-b@example.com",
		},
	}
	c := &Controller{
		config: &Config{
			ListenIP: "0.0.0.0",
			TrafficReportConfig: &TrafficReportConfig{
				Enable:               true,
				ActiveReportInterval: 300,
				ActiveTimeout:        600,
				MinReportBytes:       16 * 1024 * 1024,
			},
			AutoSpeedLimitConfig: &AutoSpeedLimitConfig{},
		},
		clientInfo: apiClient.Describe(),
		apiClient:  apiClient,
		nodeInfo:   &api.NodeInfo{NodeType: "Vless", NodeID: 1, Port: 443},
		Tag:        "Vless_0.0.0.0_443",
		userList:   &users,
		stm:        manager,
		startAt:    time.Now().Add(-10 * time.Minute),
	}
	c.normalizeTrafficReportConfig()
	c.rebuildUserTrafficCache(&users)

	emailA := c.buildUserTag(&users[0])
	upCounterA, _ := manager.RegisterCounter("user>>>" + emailA + ">>>traffic>>>uplink")
	downCounterA, _ := manager.RegisterCounter("user>>>" + emailA + ">>>traffic>>>downlink")
	emailB := c.buildUserTag(&users[1])
	upCounterB, _ := manager.RegisterCounter("user>>>" + emailB + ">>>traffic>>>uplink")
	downCounterB, _ := manager.RegisterCounter("user>>>" + emailB + ">>>traffic>>>downlink")
	upCounterA.Add(8 * 1024 * 1024)
	downCounterA.Add(1024)
	upCounterB.Add(8 * 1024 * 1024)
	downCounterB.Add(2048)

	if err := c.trafficMonitor(); err != nil {
		t.Fatal(err)
	}
	if len(apiClient.reports) != 1 {
		t.Fatalf("expected one report batch, got %d", len(apiClient.reports))
	}
	if len(apiClient.reports[0]) != 1 {
		t.Fatalf("expected traffic for same UID to be aggregated, got %#v", apiClient.reports[0])
	}
	got := apiClient.reports[0][0]
	if got.UID != 1003 || got.Upload != 16*1024*1024 || got.Download != 3072 {
		t.Fatalf("unexpected aggregated traffic payload: %#v", got)
	}
	if upCounterA.Value() != 0 || downCounterA.Value() != 0 || upCounterB.Value() != 0 || downCounterB.Value() != 0 {
		t.Fatalf("expected all reported counters reset")
	}
}

func TestTrafficMonitorReportsAuthenticatedCountersAfterUIDAggregation(t *testing.T) {
	manager := newFakeStatsManager()
	apiClient := &fakeTrafficAPI{}
	users := []api.UserInfo{
		{
			UID:   1004,
			Email: "proxy-like@example.com",
		},
		{
			UID:   1004,
			Email: "direct-like@example.com",
		},
	}
	c := &Controller{
		config: &Config{
			ListenIP: "0.0.0.0",
			TrafficReportConfig: &TrafficReportConfig{
				Enable:               true,
				ActiveReportInterval: 300,
				ActiveTimeout:        600,
				MinReportBytes:       16 * 1024 * 1024,
			},
			AutoSpeedLimitConfig: &AutoSpeedLimitConfig{},
		},
		clientInfo: apiClient.Describe(),
		apiClient:  apiClient,
		nodeInfo:   &api.NodeInfo{NodeType: "Vless", NodeID: 1, Port: 443},
		Tag:        "Vless_0.0.0.0_443",
		userList:   &users,
		stm:        manager,
		startAt:    time.Now().Add(-10 * time.Minute),
	}
	c.normalizeTrafficReportConfig()
	c.rebuildUserTrafficCache(&users)

	proxyLikeEmail := c.buildUserTag(&users[0])
	proxyLikeUp, _ := manager.RegisterCounter("user>>>" + proxyLikeEmail + ">>>traffic>>>uplink")
	proxyLikeDown, _ := manager.RegisterCounter("user>>>" + proxyLikeEmail + ">>>traffic>>>downlink")
	directLikeEmail := c.buildUserTag(&users[1])
	directLikeUp, _ := manager.RegisterCounter("user>>>" + directLikeEmail + ">>>traffic>>>uplink")
	directLikeDown, _ := manager.RegisterCounter("user>>>" + directLikeEmail + ">>>traffic>>>downlink")

	proxyLikeUp.Add(8 * 1024 * 1024)
	proxyLikeDown.Add(0)
	directLikeUp.Add(8 * 1024 * 1024)
	directLikeDown.Add(70)

	if err := c.trafficMonitor(); err != nil {
		t.Fatal(err)
	}
	if len(apiClient.reports) != 1 {
		t.Fatalf("expected authenticated user counters to report after UID aggregation, got %d reports", len(apiClient.reports))
	}
	if len(apiClient.reports[0]) != 1 {
		t.Fatalf("expected one aggregated traffic payload, got %#v", apiClient.reports[0])
	}
	got := apiClient.reports[0][0]
	if got.UID != 1004 || got.Upload != 16*1024*1024 || got.Download != 70 {
		t.Fatalf("unexpected aggregated authenticated traffic payload: %#v", got)
	}
	if proxyLikeUp.Value() != 0 || proxyLikeDown.Value() != 0 || directLikeUp.Value() != 0 || directLikeDown.Value() != 0 {
		t.Fatalf("expected all authenticated counters included in the report to reset")
	}
}
