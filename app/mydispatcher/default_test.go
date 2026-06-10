package mydispatcher

import (
	"context"
	"errors"
	"testing"

	"github.com/xtls/xray-core/common"
	"github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/common/protocol"
	"github.com/xtls/xray-core/common/session"
	"github.com/xtls/xray-core/features/policy"
	"github.com/xtls/xray-core/features/stats"

	"github.com/XrayR-project/XrayR/common/limiter"
)

type testPolicyManager struct{}

func (testPolicyManager) Type() interface{} {
	return policy.ManagerType()
}

func (testPolicyManager) Start() error {
	return nil
}

func (testPolicyManager) Close() error {
	return nil
}

func (testPolicyManager) ForLevel(uint32) policy.Session {
	return policy.Session{Stats: policy.Stats{UserUplink: true, UserDownlink: true}}
}

func (testPolicyManager) ForSystem() policy.System {
	return policy.System{}
}

type testStatsManager struct {
	counters map[string]stats.Counter
}

func newTestStatsManager() *testStatsManager {
	return &testStatsManager{counters: make(map[string]stats.Counter)}
}

func (m *testStatsManager) Type() interface{} {
	return stats.ManagerType()
}

func (m *testStatsManager) Start() error {
	return nil
}

func (m *testStatsManager) Close() error {
	return nil
}

func (m *testStatsManager) RegisterCounter(name string) (stats.Counter, error) {
	if name == "" {
		return nil, errors.New("empty counter name")
	}
	counter := new(TestCounter)
	m.counters[name] = counter
	return counter, nil
}

func (m *testStatsManager) UnregisterCounter(name string) error {
	delete(m.counters, name)
	return nil
}

func (m *testStatsManager) GetCounter(name string) stats.Counter {
	return m.counters[name]
}

func (m *testStatsManager) RegisterChannel(string) (stats.Channel, error) {
	return nil, errors.New("not implemented")
}

func (m *testStatsManager) UnregisterChannel(string) error {
	return nil
}

func (m *testStatsManager) GetChannel(string) stats.Channel {
	return nil
}

var _ policy.Manager = (*testPolicyManager)(nil)
var _ common.Runnable = (*testPolicyManager)(nil)
var _ stats.Manager = (*testStatsManager)(nil)
var _ common.Runnable = (*testStatsManager)(nil)

func TestUserStatsCanBeDisabledForTag(t *testing.T) {
	manager := newTestStatsManager()
	d := &DefaultDispatcher{
		policy:      testPolicyManager{},
		stats:       manager,
		Limiter:     limiter.New(),
		noStatsTags: make(map[string]struct{}),
	}
	tag := "Vless_0.0.0.0_443"
	email := tag + "|user@example.com|1001"
	ctx := session.ContextWithInbound(context.Background(), &session.Inbound{
		Tag:    tag,
		Source: net.TCPDestination(net.LocalHostIP, 12345),
		User: &protocol.MemoryUser{
			Email: email,
			Level: 0,
		},
	})

	if _, _, err := d.getLink(ctx, net.Network_TCP, session.SniffingRequest{}); err != nil {
		t.Fatal(err)
	}
	if len(manager.counters) != 2 {
		t.Fatalf("expected enabled user stats to register 2 counters, got %d", len(manager.counters))
	}

	manager = newTestStatsManager()
	d.stats = manager
	d.SetUserStatsDisabledForTag(tag, true)
	if _, _, err := d.getLink(ctx, net.Network_TCP, session.SniffingRequest{}); err != nil {
		t.Fatal(err)
	}
	if len(manager.counters) != 0 {
		t.Fatalf("expected disabled user stats to register no counters, got %d", len(manager.counters))
	}

	d.SetUserStatsDisabledForTag(tag, false)
	if _, _, err := d.getLink(ctx, net.Network_TCP, session.SniffingRequest{}); err != nil {
		t.Fatal(err)
	}
	if len(manager.counters) != 2 {
		t.Fatalf("expected re-enabled user stats to register 2 counters, got %d", len(manager.counters))
	}
}
