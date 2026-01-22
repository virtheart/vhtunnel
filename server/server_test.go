package server

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"vhtunnel/pkg/msg"
)

func TestServerHandleLogin_IgnoresClientProvidedRunID(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/auth/verify" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"data":{"valid":true,"username":"u","user_id":1,"plan":{"name":"Pro","max_total_concurrency":10,"max_tunnel_concurrency":2}}}`))
	}))
	defer ts.Close()

	s := &Server{
		consoleClient: NewConsoleClient(ts.URL, "node-secret"),
		concurrency:   NewConcurrencyManager(),
	}

	serverConn, clientConn := net.Pipe()
	defer serverConn.Close()
	defer clientConn.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		s.handleLogin(serverConn, &msg.Login{
			Token: "t",
			RunID: "attacker_runid",
		})
	}()

	respMsg, err := msg.ReadMsg(clientConn)
	if err != nil {
		t.Fatalf("read LoginResp error: %v", err)
	}
	resp, ok := respMsg.(*msg.LoginResp)
	if !ok {
		t.Fatalf("unexpected response type: %T", respMsg)
	}
	if resp.Error != "" {
		t.Fatalf("unexpected LoginResp error: %s", resp.Error)
	}
	if resp.RunID == "" {
		t.Fatalf("expected non-empty run_id")
	}
	if resp.RunID == "attacker_runid" || strings.Contains(resp.RunID, "attacker") {
		t.Fatalf("expected server-generated run_id, got %q", resp.RunID)
	}

	_ = clientConn.Close()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("handleLogin did not exit in time")
	}
}

