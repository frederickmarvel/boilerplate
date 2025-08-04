package main

import (
	// Import app and config for initialization
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/engine/rest/server"
	_ "gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/config"

	_ "gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/app"

	"fmt"
	"os"

	"github.com/spf13/viper"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/constant"
	"gitlab.com/hmcorp/earn-pool/integration/clog"
	cfg "gitlab.com/hmcorp/earn-sdk/config"
	"gitlab.com/hmcorp/go-sdk/utils"
	"gitlab.com/hmcorp/go-sdk/utils/constants/types"
)

func init() {
	// Initialize logging
	clog.Initialize(types.IntegrationConfig{
		Host:      viper.GetString(cfg.EarnPoolGrpcHost),
		Port:      viper.GetString(cfg.EarnPoolGrpcPort),
		ClientID:  utils.VarToPointer(viper.GetString(constant.CLOG_ID)),
		ClientKey: utils.VarToPointer(viper.GetString(constant.CLOG_KEY)),
		VerifyTLS: false,
	})
}

func main() {
	// Create and start server
	svr := server.NewServer()
	if err := svr.Start(); err != nil {
		fmt.Printf("Server error: %v\n", err)
		os.Exit(1)
	}
}
