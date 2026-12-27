package mcp

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func NewServer() *mcp.Server {
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "clonopher",
			Version: "0.1.0",
		},
		nil,
	)

	return server
}
