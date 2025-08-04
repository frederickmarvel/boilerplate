package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"git.verzth.work/go/jumper/v2"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/database"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/helpers"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/model/entity"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/repository"
	"gitlab.com/hmcorp/go-sdk/utils"
	"net/http"
	"strings"
)

type RestAppIdCtxKey string

var restAppIdCtxKey RestAppIdCtxKey = "_rest_app_id"

// RestApplicationAuthMiddleware is a placeholder middleware for application authentication
func RestApplicationAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer helpers.LogAndRecoverHttpPanic(w)
		var req = jumper.TouchRequest(r, w)
		var res = jumper.PlugResponse(w)

		ip := req.ClientIP
		clientID := req.Header("x-client-id")

		if clientID == "" {
			resp := helpers.NewResponse(0, "AUTHAPNPX", "X-Client-ID not found")
			_ = res.ReplyCustom(http.StatusOK, resp)
			return
		}

		appRepo := repository.NewApplicationRepository(database.GetDB())
		app, err := appRepo.ForCode(clientID).Get(r.Context())
		if err != nil {
			resp := helpers.NewResponse(0, "AUTHCRAPN", "Application not found")
			_ = res.ReplyCustom(http.StatusOK, resp)
			return
		}

		if app == nil {
			resp := helpers.NewResponse(0, "AUTHCRAPN", "Application not found")
			_ = res.ReplyCustom(http.StatusOK, resp)
			return
		}

		if app.IsActive != 1 {
			resp := helpers.NewResponse(0, "AUTHAPINC", "Application not active")
			_ = res.ReplyCustom(http.StatusOK, resp)
			return
		}

		if app.IsSuspended != 0 {
			resp := helpers.NewResponse(0, "AUTHAPSPN", "Application suspended")
			_ = res.ReplyCustom(http.StatusOK, resp)
			return
		}

		hs, err := appRepo.ForApplicationID(app.ID).ForIPs(ip).GetHosts(r.Context())

		if err != nil {
			resp := helpers.NewResponse(0, "CLIPADINV", "Host not eligible")
			_ = res.ReplyCustom(http.StatusOK, resp)
			return
		}

		if len(hs) == 0 {
			resp := helpers.NewResponse(0, "CLIPADINV", "Host not eligible")
			_ = res.ReplyCustom(http.StatusOK, resp)
			return
		}

		auth := req.Header("authorization")
		crs := strings.Split(auth, " ")
		if len(crs) != 2 {
			resp := helpers.NewResponse(0, "AUTHCRFMI", "Authorization format invalid")
			_ = res.ReplyCustom(http.StatusOK, resp)
			return
		}

		switch crs[0] {
		case "Bearer":
			h := sha256.New()
			h.Write([]byte(app.ServerKey))
			hash := h.Sum(nil)

			if crs[1] != hex.EncodeToString(hash) {
				resp := helpers.NewResponse(0, "AUTHCRVXX", "Authorization Bearer failed")
				_ = res.ReplyCustom(http.StatusOK, resp)
				return
			}

			ctx := context.WithValue(r.Context(), restAppIdCtxKey, app)
			r = r.WithContext(ctx)
		case "TOTP":
			timeBaseApp := timeBased
			if app.TotpFactor > 0 {
				timeBaseApp = app.TotpFactor
			}

			vf := utils.VerifySignature(app.ClientKey.String(), crs[1], int64(timeBaseApp))
			if !vf {
				resp := helpers.NewResponse(0, "AUTHCRVXX", "Authorization TOTP failed")
				_ = res.ReplyCustom(http.StatusOK, resp)
				return
			}

			ctx := context.WithValue(r.Context(), restAppIdCtxKey, app)
			r = r.WithContext(ctx)
		default:
			resp := helpers.NewResponse(0, "AUTHCRTYI", "Authorization type invalid")
			_ = res.ReplyCustom(http.StatusOK, resp)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// GetRestApp retrieves the application from the request context
func GetRestApp(ctx context.Context) (*entity.Application, bool) {
	app, ok := ctx.Value(restAppIdCtxKey).(*entity.Application)
	if ok && app.ID == 0 {
		return app, false
	}
	return app, ok
}
