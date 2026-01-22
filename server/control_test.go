package server

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"vhtunnel/pkg/msg"

	"github.com/stretchr/testify/assert"
)

func TestControl_HandleNewProxy(t *testing.T) {
	// 1. Mock Console Server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/tunnels/check_permission" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"code":0,"msg":"success"}`))
			return
		}
		if r.URL.Path == "/api/v1/tunnels/100/status" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	// 2. Setup Control
	client := NewConsoleClient(ts.URL, "secret")

	// Create a pipe to simulate connection
	serverConn, clientConn := net.Pipe()

	concurrency := NewConcurrencyManager()
	quota := PlanQuota{
		MaxTotalConcurrency:  100,
		MaxTunnelConcurrency: 10,
	}

	ctl := NewControl(serverConn, client, nil, "testuser", 1, quota, concurrency)

	// 3. Run Control in goroutine
	go ctl.Run()

	// 4. Send NewProxy message from clientConn
	newProxyMsg := &msg.NewProxy{
		ProxyName:  "test-proxy",
		ProxyType:  "tcp",
		RemotePort: 8080,
		TunnelID:   100,
	}
	err := msg.WriteMsg(clientConn, newProxyMsg)
	assert.NoError(t, err)

	// 5. Read response
	rawResp, err := msg.ReadMsg(clientConn)
	assert.NoError(t, err)

	resp, ok := rawResp.(*msg.NewProxyResp)
	assert.True(t, ok)
	assert.Empty(t, resp.Error)
	assert.Equal(t, "test-proxy", resp.ProxyName)

	// Cleanup
	clientConn.Close()
	// serverConn will be closed by Control when read fails or done
}

func TestControl_PermissionDenied(t *testing.T) {
	// Mock Server returns 403
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/tunnels/check_permission" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
	}))
	defer ts.Close()

	client := NewConsoleClient(ts.URL, "secret")
	serverConn, clientConn := net.Pipe()
	ctl := NewControl(serverConn, client, nil, "testuser", 1, PlanQuota{Name: "Free", MaxTotalConcurrency: 100, MaxTunnelConcurrency: 10}, NewConcurrencyManager())

	go ctl.Run()

	err := msg.WriteMsg(clientConn, &msg.NewProxy{
		ProxyName: "denied-proxy",
		ProxyType: "tcp",
		TunnelID:  101,
	})
	assert.NoError(t, err)

	rawResp, err := msg.ReadMsg(clientConn)
	assert.NoError(t, err)

	resp, ok := rawResp.(*msg.NewProxyResp)
	assert.True(t, ok)
	assert.Contains(t, resp.Error, "Permission denied")

	clientConn.Close()
}
