// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ListInfoRequest struct{}

func (s *Server) HandleListInfo(ctx context.Context, req *mcp.CallToolRequest, _ ListInfoRequest) (*mcp.CallToolResult, any, error) {
	stats := s.service.LatestStats()

	responseJSON, err := json.Marshal(stats)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal list info response: %w", err)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(responseJSON)},
		},
	}, nil, nil
}
