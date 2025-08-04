package middleware

import (
	"context"
	"fmt"
	"runtime/debug"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func AlwaysLoggingDeciderServer(ctx context.Context, fullMethodName string, servingObject interface{}) bool {
	return true
}

func RecoveryHandlerFunc(p interface{}) (err error) {
	fmt.Println("[PANIC]", p)
	fmt.Println(string(debug.Stack()))
	return status.Errorf(codes.Internal, "%s", p)
}
