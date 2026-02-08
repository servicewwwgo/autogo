// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package mcp

import (
	"context"

	v1 "autogo/api/mcp/v1"
)

type IMcpV1 interface {
	HandleJSONRPC(ctx context.Context, req *v1.HandleJSONRPCReq) (res *v1.HandleJSONRPCRes, err error)
	HealthCheck(ctx context.Context, req *v1.HealthCheckReq) (res *v1.HealthCheckRes, err error)
	Root(ctx context.Context, req *v1.RootReq) (res *v1.RootRes, err error)
}
