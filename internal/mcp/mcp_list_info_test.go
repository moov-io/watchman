// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package mcp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/moov-io/watchman/internal/download"
	"github.com/stretchr/testify/require"
)

func TestGetListInfo_ReturnsListStats(t *testing.T) {
	srv := newTestServer(t)

	result, extra, err := srv.HandleListInfo(context.Background(), &mcpsdk.CallToolRequest{}, ListInfoRequest{})
	require.NoError(t, err)
	require.Nil(t, extra)
	require.Len(t, result.Content, 1)

	text := result.Content[0].(*mcpsdk.TextContent).Text
	var stats download.Stats
	require.NoError(t, json.Unmarshal([]byte(text), &stats))

	require.Greater(t, stats.Lists["us_ofac"], 0)
	require.NotEmpty(t, stats.ListHashes["us_ofac"])
	require.False(t, stats.EndedAt.IsZero())
}

func TestGetListInfo_HTTPIntegration(t *testing.T) {
	srv := newTestServer(t)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"get_list_info","arguments":{}}}`
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, ts.URL, strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")

	resp, err := ts.Client().Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(respBody))
	require.Contains(t, string(respBody), "us_ofac")
	require.Contains(t, string(respBody), "listHashes")
}
