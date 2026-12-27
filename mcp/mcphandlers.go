package mcp

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func CreateNewPayload() func(
	context.Context,
	*mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {

	return nil
}

// now we need to use the new arch to generate payloads for mcp.

// // func ListPendingRequests(
// // 	service interaction.Service,
// // ) func(
// // 	context.Context,
// // 	*mcp.CallToolRequest,
// // 	ListPendingInput,
// // ) (*mcp.CallToolResult, ListPendingOutput, error) {

// // 	return func(
// // 		ctx context.Context,
// // 		req *mcp.CallToolRequest,
// // 		input ListPendingInput,
// // 	) (*mcp.CallToolResult, ListPendingOutput, error) {

// // 		requests, err := service.ListPending(
// // 			ctx,
// // 			input.JobID,
// // 			input.Limit,
// // 		)
// // 		if err != nil {
// // 			return nil, ListPendingOutput{}, err
// // 		}

// // 		output := ListPendingOutput{
// // 			Count:    len(requests),
// // 			Requests: requests,
// // 		}

// // 		return nil, output, nil
// // 	}
// // }
