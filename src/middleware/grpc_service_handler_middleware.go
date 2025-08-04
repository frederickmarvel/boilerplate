package middleware

import (
	"context"
	"google.golang.org/grpc"
)

func MitigationServiceUnaryServerInterceptor(code string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
		/*if !servicepool.GetStatusService(code) {
			rsp := &navcore.ResponseErr{
				Status:        utils.VarToPointer[int32](0),
				StatusNumber:  "5000001",
				StatusCode:    "INACTVSVC",
				StatusService: viper.GetInt32("STATUS_SERVICE"),
				Message:       "Undermaintance",
			}
			return rsp, nil
		}*/

		return handler(ctx, req)
	}
}

func MitigationServiceStreamInterceptor(code string) grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		return handler(srv, ss)
	}
}
