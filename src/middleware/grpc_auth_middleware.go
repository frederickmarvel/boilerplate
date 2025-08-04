package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"strings"

	"github.com/spf13/viper"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/proto"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/database"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/model/entity"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/repository"
	"gitlab.com/hmcorp/earn-sdk/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
)

const timeBased = 10
const AppKey = "_app_"

func AuthUnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
		/*if !servicepool.GetSid(code) {
			rsp := &proto.GenericResponse{
				Status:        0,
				Code:    "INACTVSVC",
				Sid: viper.GetString("STATUS_SERVICE"),
				Message:       "Undermaintance",
			}
			return rsp, nil
		}*/

		if info.FullMethod == "/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo" {
			return handler(ctx, req)
		}

		ip, ok := getRemoteAddressFromContext(ctx)
		if !ok {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "CLIPADINV",
				Message: "Problem with client address",
			}
			return rsp, nil
		}

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHCRNFX",
				Message: "Authorization not found",
			}
			return rsp, nil
		}

		clientID := md.Get("x-client-id")
		if len(clientID) != 1 {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHAPNPX",
				Message: "X-Client-ID not found",
			}
			return rsp, nil
		}

		appRepo := repository.NewApplicationRepository(database.GetDB())
		ap, err := appRepo.ForCode(clientID[0]).Get(ctx)
		if err != nil {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHCRAPN",
				Message: "Application not found",
			}
			return rsp, nil
		}

		if ap == nil {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHCRAPN",
				Message: "Application not found",
			}
			return rsp, nil
		}

		if ap.IsActive != 1 {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHAPINC",
				Message: "Application not active",
			}
			return rsp, nil
		}

		if ap.IsSuspended != 0 {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHAPSPN",
				Message: "Application suspended",
			}
			return rsp, nil
		}

		hs, err := appRepo.ForApplicationID(ap.ID).ForIPs(ip).GetHosts(ctx)

		if err != nil {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "CLIPADINV",
				Message: "Host not eligible",
			}
			return rsp, nil
		}

		if len(hs) == 0 {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "CLIPADINV",
				Message: "Host not eligible",
			}
			return rsp, nil
		}

		auth := md.Get("authorization")
		if len(auth) != 1 {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHCRNPX",
				Message: "Authorization not provided",
			}
			return rsp, nil
		}

		crs := strings.Split(auth[0], " ")
		if len(crs) != 2 {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHCRFMI",
				Message: "Authorization format invalid",
			}
			return rsp, nil
		}

		switch crs[0] {
		case "Bearer":
			h := sha256.New()
			h.Write([]byte(ap.ServerKey))
			hash := h.Sum(nil)

			if crs[1] != hex.EncodeToString(hash) {
				rsp := &proto.GenericResponse{
					Sid:     viper.GetString("STATUS_SERVICE"),
					Status:  0,
					Code:    "AUTHCRVXX",
					Message: "Authorization Bearer failed",
				}
				return rsp, nil
			}
		case "TOTP":
			timeBaseApp := timeBased
			if ap.TotpFactor > 0 {
				timeBaseApp = ap.TotpFactor
			}

			vf := utils.VerifySignature(ap.ClientKey.String(), crs[1], int64(timeBaseApp))
			if !vf {
				rsp := &proto.GenericResponse{
					Sid:     viper.GetString("STATUS_SERVICE"),
					Status:  0,
					Code:    "AUTHCRVXX",
					Message: "Authorization failed",
				}
				return rsp, nil
			}
		default:
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHCRTYI",
				Message: "Authorization type invalid",
			}
			return rsp, nil
		}

		ctx = context.WithValue(ctx, AppKey, ap)

		return handler(ctx, req)
	}
}

func AuthStreamServerInterceptor() grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if info.FullMethod == "/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo" {
			return handler(srv, ss)
		}

		ip, ok := getRemoteAddressFromContext(ss.Context())
		if !ok {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "CLIPADINV",
				Message: "Problem with client address",
			}
			rspJson, _ := json.Marshal(rsp)
			return errors.New(string(rspJson))
		}

		md, ok := metadata.FromIncomingContext(ss.Context())
		if !ok {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHCRNFX",
				Message: "Authorization not found",
			}
			rspJson, _ := json.Marshal(rsp)
			return errors.New(string(rspJson))
		}

		clientID := md.Get("x-client-id")
		if len(clientID) != 1 {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHAPNPX",
				Message: "X-Client-ID not found",
			}
			rspJson, _ := json.Marshal(rsp)
			return errors.New(string(rspJson))
		}

		appRepo := repository.NewApplicationRepository(database.GetDB())
		ap, err := appRepo.ForCode(clientID[0]).Get(ss.Context())
		if err != nil {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHCRAPN",
				Message: "Application not found",
			}
			rspJson, _ := json.Marshal(rsp)
			return errors.New(string(rspJson))
		}

		if ap == nil {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHCRAPN",
				Message: "Application not found",
			}
			rspJson, _ := json.Marshal(rsp)
			return errors.New(string(rspJson))
		}

		if ap.IsActive != 1 {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHAPINC",
				Message: "Application not active",
			}
			rspJson, _ := json.Marshal(rsp)
			return errors.New(string(rspJson))
		}

		if ap.IsSuspended != 0 {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHAPSPN",
				Message: "Application suspended",
			}
			rspJson, _ := json.Marshal(rsp)
			return errors.New(string(rspJson))
		}

		hs, err := appRepo.ForApplicationID(ap.ID).ForIPs(ip).GetHosts(ss.Context())

		if err != nil {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "CLIPADINV",
				Message: "Host not eligible",
			}
			rspJson, _ := json.Marshal(rsp)
			return errors.New(string(rspJson))
		}

		if len(hs) == 0 {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "CLIPADINV",
				Message: "Host not eligible",
			}
			rspJson, _ := json.Marshal(rsp)
			return errors.New(string(rspJson))
		}

		auth := md.Get("authorization")
		if len(auth) != 1 {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHCRNPX",
				Message: "Authorization not provided",
			}
			rspJson, _ := json.Marshal(rsp)
			return errors.New(string(rspJson))
		}

		crs := strings.Split(auth[0], " ")
		if len(crs) != 2 {
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHCRFMI",
				Message: "Authorization format invalid",
			}
			rspJson, _ := json.Marshal(rsp)
			return errors.New(string(rspJson))
		}

		switch crs[0] {
		case "Bearer":
			h := sha256.New()
			h.Write([]byte(ap.ServerKey))
			hash := h.Sum(nil)

			if crs[1] != hex.EncodeToString(hash) {
				rsp := &proto.GenericResponse{
					Sid:     viper.GetString("STATUS_SERVICE"),
					Status:  0,
					Code:    "AUTHCRVXX",
					Message: "Authorization Bearer failed",
				}
				rspJson, _ := json.Marshal(rsp)
				return errors.New(string(rspJson))
			}
		case "TOTP":
			timeBaseApp := timeBased
			if ap.TotpFactor > 0 {
				timeBaseApp = ap.TotpFactor
			}

			vf := utils.VerifySignature(ap.ClientKey.String(), crs[1], int64(timeBaseApp))
			if !vf {
				rsp := &proto.GenericResponse{
					Sid:     viper.GetString("STATUS_SERVICE"),
					Status:  0,
					Code:    "AUTHCRVXX",
					Message: "Authorization failed",
				}
				rspJson, _ := json.Marshal(rsp)
				return errors.New(string(rspJson))
			}
		default:
			rsp := &proto.GenericResponse{
				Sid:     viper.GetString("STATUS_SERVICE"),
				Status:  0,
				Code:    "AUTHCRTYI",
				Message: "Authorization type invalid",
			}
			rspJson, _ := json.Marshal(rsp)
			return errors.New(string(rspJson))
		}

		ctx := context.WithValue(ss.Context(), AppKey, ap)

		err = handler(srv, &wrappedServerStream{ss, ctx})
		if err != nil {
			return err
		}

		return handler(srv, ss)
	}
}

func getRemoteAddressFromContext(ctx context.Context) (string, bool) {
	p, ok := peer.FromContext(ctx)
	if !ok {
		return "", false
	}

	if tcpAddr, ok := p.Addr.(*net.TCPAddr); ok {
		return tcpAddr.IP.String(), true
	}

	return "", false
}

type wrappedServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedServerStream) Context() context.Context {
	return w.ctx
}

func GetApp(ctx context.Context) (*entity.Application, error) {
	app := ctx.Value("_app_")
	if app == nil {
		return nil, errors.New("app not found")
	}

	return app.(*entity.Application), nil
}
