package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/XrayR-project/XrayR/api"
	"github.com/XrayR-project/XrayR/api/newV2board"
	"github.com/XrayR-project/XrayR/api/pmpanel"
	"github.com/XrayR-project/XrayR/api/proxypanel"
	"github.com/XrayR-project/XrayR/api/sspanel"
	"github.com/XrayR-project/XrayR/api/v2board"
	"github.com/XrayR-project/XrayR/api/v2raysocks"
)

func TestPanelReportUserTrafficInterfaces(t *testing.T) {
	tests := []struct {
		name         string
		nodeType     string
		newClient    func(*api.Config) api.API
		wantPath     string
		wantQuery    map[string]string
		responseBody string
		assertBody   func(*testing.T, []byte)
	}{
		{
			name:         "SSpanel",
			nodeType:     "Vless",
			newClient:    func(config *api.Config) api.API { return sspanel.New(config) },
			wantPath:     "/mod_mu/users/traffic",
			wantQuery:    map[string]string{"node_id": "1"},
			responseBody: `{"ret":1,"data":{}}`,
			assertBody: func(t *testing.T, body []byte) {
				var payload struct {
					Data []struct {
						UID      int   `json:"user_id"`
						Upload   int64 `json:"u"`
						Download int64 `json:"d"`
					} `json:"data"`
				}
				if err := json.Unmarshal(body, &payload); err != nil {
					t.Fatal(err)
				}
				assertTraffic(t, payload.Data[0].UID, payload.Data[0].Upload, payload.Data[0].Download)
			},
		},
		{
			name:         "V2board",
			nodeType:     "Vless",
			newClient:    func(config *api.Config) api.API { return v2board.New(config) },
			wantPath:     "/api/v1/server/Deepbwork/submit",
			wantQuery:    map[string]string{"node_id": "1"},
			responseBody: `{"data":true}`,
			assertBody: func(t *testing.T, body []byte) {
				var payload []struct {
					UID      int   `json:"user_id"`
					Upload   int64 `json:"u"`
					Download int64 `json:"d"`
				}
				if err := json.Unmarshal(body, &payload); err != nil {
					t.Fatal(err)
				}
				assertTraffic(t, payload[0].UID, payload[0].Upload, payload[0].Download)
			},
		},
		{
			name:         "NewV2board",
			nodeType:     "V2ray",
			newClient:    func(config *api.Config) api.API { return newV2board.New(config) },
			wantPath:     "/api/v1/server/UniProxy/push",
			wantQuery:    map[string]string{"node_id": "1", "node_type": "vless"},
			responseBody: `{"data":true}`,
			assertBody: func(t *testing.T, body []byte) {
				var payload map[string][]int64
				if err := json.Unmarshal(body, &payload); err != nil {
					t.Fatal(err)
				}
				got := payload["1001"]
				if len(got) != 2 {
					t.Fatalf("unexpected NewV2board payload: %#v", payload)
				}
				assertTraffic(t, 1001, got[0], got[1])
			},
		},
		{
			name:         "PMpanel",
			nodeType:     "Vless",
			newClient:    func(config *api.Config) api.API { return pmpanel.New(config) },
			wantPath:     "/api/traffic",
			responseBody: `{"ret":200,"data":{}}`,
			assertBody: func(t *testing.T, body []byte) {
				var payload struct {
					Type   string `json:"type"`
					NodeID int    `json:"nodeId"`
					Users  []struct {
						UID      int   `json:"id"`
						Upload   int64 `json:"up"`
						Download int64 `json:"down"`
					} `json:"users"`
				}
				if err := json.Unmarshal(body, &payload); err != nil {
					t.Fatal(err)
				}
				if payload.Type != "v2ray" || payload.NodeID != 1 {
					t.Fatalf("unexpected PMpanel envelope: %#v", payload)
				}
				assertTraffic(t, payload.Users[0].UID, payload.Users[0].Upload, payload.Users[0].Download)
			},
		},
		{
			name:         "Proxypanel",
			nodeType:     "Vless",
			newClient:    func(config *api.Config) api.API { return proxypanel.New(config) },
			wantPath:     "/api/v2ray/v1/userTraffic/1",
			responseBody: `{"status":"success","data":{}}`,
			assertBody: func(t *testing.T, body []byte) {
				var payload []struct {
					UID      int   `json:"uid"`
					Upload   int64 `json:"upload"`
					Download int64 `json:"download"`
				}
				if err := json.Unmarshal(body, &payload); err != nil {
					t.Fatal(err)
				}
				assertTraffic(t, payload[0].UID, payload[0].Upload, payload[0].Download)
			},
		},
		{
			name:         "V2RaySocks",
			nodeType:     "Vless",
			newClient:    func(config *api.Config) api.API { return v2raysocks.New(config) },
			wantPath:     "/",
			wantQuery:    map[string]string{"node_id": "1", "act": "submit", "nodetype": "vless"},
			responseBody: `{"data":true}`,
			assertBody: func(t *testing.T, body []byte) {
				var payload []struct {
					UID      int   `json:"user_id"`
					Upload   int64 `json:"u"`
					Download int64 `json:"d"`
				}
				if err := json.Unmarshal(body, &payload); err != nil {
					t.Fatal(err)
				}
				assertTraffic(t, payload[0].UID, payload[0].Upload, payload[0].Download)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tt.wantPath {
					t.Fatalf("unexpected path: got %s want %s", r.URL.Path, tt.wantPath)
				}
				for key, want := range tt.wantQuery {
					if got := r.URL.Query().Get(key); got != want {
						t.Fatalf("unexpected query %s: got %s want %s", key, got, want)
					}
				}
				var body []byte
				if r.Body != nil {
					defer r.Body.Close()
					var err error
					body, err = io.ReadAll(r.Body)
					if err != nil {
						t.Fatal(err)
					}
				}
				tt.assertBody(t, body)
				_, _ = w.Write([]byte(tt.responseBody))
			}))
			defer server.Close()

			client := tt.newClient(&api.Config{
				APIHost:     server.URL,
				Key:         "test-key",
				NodeID:      1,
				NodeType:    tt.nodeType,
				EnableVless: true,
			})
			traffic := []api.UserTraffic{{
				UID:      1001,
				Upload:   123,
				Download: 456,
			}}
			if err := client.ReportUserTraffic(&traffic); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func assertTraffic(t *testing.T, uid int, upload int64, download int64) {
	t.Helper()
	if uid != 1001 || upload != 123 || download != 456 {
		t.Fatalf("unexpected traffic: uid=%d upload=%d download=%d", uid, upload, download)
	}
}
