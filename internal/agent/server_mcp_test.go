package agent

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	brandmcpgo "github.com/giantswarm/mcp-toolkit/brand/mcpgo"
	"github.com/mark3labs/mcp-go/mcp"
)

// A body beyond the bound is refused, and the endpoint keeps answering.
func TestMCPBodyIsBounded(t *testing.T) {
	ms, err := NewMCPServer(nil, "streamable-http", nil, false)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(ms.httpHandler())
	defer ts.Close()
	post := func(body string) int {
		req, err := http.NewRequest(http.MethodPost, ts.URL+"/mcp", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}

	big := `{"jsonrpc":"2.0","id":1,"method":"ping","params":{"pad":"` + strings.Repeat("x", maxBodyBytes) + `"}}`
	if got := post(big); got < 400 {
		t.Errorf("oversized body: status %d, want an error", got)
	}
	if got := post(`{"jsonrpc":"2.0","id":2,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}`); got != http.StatusOK {
		t.Errorf("initialize: status %d, want 200", got)
	}
}

// The initialize result names the Giant Swarm logo as the server's icon.
func TestMCPServerAdvertisesIcon(t *testing.T) {
	ms, err := NewMCPServer(nil, "streamable-http", nil, false)
	if err != nil {
		t.Fatal(err)
	}
	msg := ms.mcpServer.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}`))
	resp, ok := msg.(mcp.JSONRPCResponse)
	if !ok {
		t.Fatalf("initialize: got %T, want a response", msg)
	}
	result, ok := resp.Result.(mcp.InitializeResult)
	if !ok {
		t.Fatalf("initialize result: got %T", resp.Result)
	}
	want := brandmcpgo.GiantSwarmIcon()
	if got := result.ServerInfo.Icons; len(got) != 1 || got[0].Src != want.Src || got[0].MIMEType != want.MIMEType {
		t.Errorf("serverInfo.icons = %v, want the Giant Swarm icon", got)
	}
}

// Every tool states all four hints; only call_tool, which runs any tool of
// the connected server, may change anything.
func TestMCPToolAnnotations(t *testing.T) {
	ms, err := NewMCPServer(nil, "streamable-http", nil, false)
	if err != nil {
		t.Fatal(err)
	}
	tools := ms.mcpServer.ListTools()
	if len(tools) != 9 {
		t.Fatalf("got %d tools, want 9", len(tools))
	}
	for name, registered := range tools {
		a := registered.Tool.Annotations
		if a.ReadOnlyHint == nil || a.DestructiveHint == nil || a.IdempotentHint == nil || a.OpenWorldHint == nil {
			t.Errorf("%s: a hint is unset: %+v", name, a)
			continue
		}
		readOnly := name != "call_tool"
		if *a.ReadOnlyHint != readOnly || *a.DestructiveHint == readOnly || *a.IdempotentHint != readOnly || !*a.OpenWorldHint {
			t.Errorf("%s: readOnly=%t destructive=%t idempotent=%t openWorld=%t, want readOnly=%t",
				name, *a.ReadOnlyHint, *a.DestructiveHint, *a.IdempotentHint, *a.OpenWorldHint, readOnly)
		}
	}
}
