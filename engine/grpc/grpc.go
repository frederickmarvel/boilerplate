package main

import (
	_ "gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/config"

	"fmt"
	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	grpc_logrus "github.com/grpc-ecosystem/go-grpc-middleware/logging/logrus"
	grpc_recovery "github.com/grpc-ecosystem/go-grpc-middleware/recovery"
	"github.com/spf13/viper"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/app"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/constant"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/middleware"
	"gitlab.com/hmcorp/earn-pool/integration/clog"
	"gitlab.com/hmcorp/go-sdk/utils"
	"gitlab.com/hmcorp/go-sdk/utils/constants/types"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"log"
	"net"
	dbg "runtime/debug"
)

func init() {
	fmt.Println("Initializing")
	clog.Initialize(types.IntegrationConfig{
		Host:      viper.GetString(constant.POOL_HOST),
		Port:      viper.GetString(constant.POOL_PORT),
		ClientID:  utils.VarToPointer(viper.GetString(constant.POOL_CLIENT_ID)),
		ClientKey: utils.VarToPointer(viper.GetString(constant.POOL_CLIENT_KEY)),
		VerifyTLS: false,
	})

	fmt.Println("Initialize done")
}

func main() {
	fmt.Println("Running")
	defer func() {
		e := recover()
		if e != nil {
			fmt.Println(e, string(dbg.Stack()))
		}
	}()
	grpcPort := ":" + viper.GetString(constant.GRPC_PORT)
	lis, err := net.Listen("tcp", grpcPort)
	if err != nil {
		log.Fatalf("Failed to listen on port %s: %v", grpcPort, err)
	}

	grpc_logrus.ReplaceGrpcLogger(app.LoggerEntry)
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(
			grpc_middleware.ChainUnaryServer(
				grpc_logrus.UnaryServerInterceptor(app.LoggerEntry),
				grpc_logrus.PayloadUnaryServerInterceptor(app.LoggerEntry, middleware.AlwaysLoggingDeciderServer),
				grpc_recovery.UnaryServerInterceptor(
					grpc_recovery.WithRecoveryHandler(middleware.RecoveryHandlerFunc),
				),
				middleware.MitigationServiceUnaryServerInterceptor("NAVSVC"),
				middleware.AuthUnaryServerInterceptor(),
			),
		),
		grpc.StreamInterceptor(
			grpc_middleware.ChainStreamServer(
				grpc_logrus.StreamServerInterceptor(app.LoggerEntry),
				grpc_logrus.PayloadStreamServerInterceptor(app.LoggerEntry, middleware.AlwaysLoggingDeciderServer),
				grpc_recovery.StreamServerInterceptor(
					grpc_recovery.WithRecoveryHandler(middleware.RecoveryHandlerFunc),
				),
				middleware.MitigationServiceStreamInterceptor("NAVSVC"),
				middleware.AuthStreamServerInterceptor(),
			),
		),
	)

	//prdCtrl, _ := grpcdi.InitializeProductControllerGRPC()

	//proto.RegisterProductServer(grpcServer, prdCtrl)

	if viper.GetString("MODE") != "prod" || viper.GetString("MODE") != "production" {
		fmt.Println("Registering reflection service on gRPC server")
		reflection.Register(grpcServer)
	}

	fmt.Printf("server listening at %v\n", lis.Addr())

	if err := grpcServer.Serve(lis); err != nil {
		fmt.Println(err)
		log.Fatalf("Failed to serve gRPC server over port %s: %v", grpcPort, err)
	}
}
