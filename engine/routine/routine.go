package main

import (
	_ "gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/config"

	_ "gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/app"

	"context"
	"fmt"
	dbg "runtime/debug"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/adhocore/gronx"
	"github.com/go-co-op/gocron"
	"github.com/spf13/viper"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/constant"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/database"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/repository"
	"gitlab.com/hmcorp/earn-pool/integration/clog"
	cfg "gitlab.com/hmcorp/earn-sdk/config"
	"gitlab.com/hmcorp/go-sdk/utils"
	"gitlab.com/hmcorp/go-sdk/utils/constants/types"
)

func init() {
	clog.Initialize(types.IntegrationConfig{
		Host:      viper.GetString(cfg.EarnPoolGrpcHost),
		Port:      viper.GetString(cfg.EarnPoolGrpcPort),
		ClientID:  utils.VarToPointer(viper.GetString(constant.CLOG_ID)),
		ClientKey: utils.VarToPointer(viper.GetString(constant.CLOG_KEY)),
		VerifyTLS: false,
	})
}

func main() {
	defer func() {
		e := recover()
		if e != nil {
			fmt.Println(e)
			clog.SendclogRPC(clog.ClogRPC{
				Event:   constant.ClogEventError,
				Level:   clog.ERROR,
				Title:   "Routine - Error",
				Message: fmt.Sprintf("%s\n%s", e, string(dbg.Stack())),
				Fields: []clog.ClogFieldRPC{
					{Key: "Error", Value: e},
					{Key: "Stack", Value: string(dbg.Stack())},
				},
			}, clog.LogDiscord)
		}
	}()

	if viper.Get("MODE") == "development" {
		println("Running in development mode")
	}

	lc, _ := time.LoadLocation("Asia/Jakarta")
	s := gocron.NewScheduler(lc)

	startTime, _ := time.Parse(time.RFC3339, "2023-01-01T00:00:00+07:00")

	scheduledAt := map[string]*time.Time{}
	gron := gronx.New()

	db := database.GetDB()
	schRepo := repository.NewSchedulerRepository(db)

	s.StartAt(startTime).Every(15).Second().Do(func() {
		ctx, done := context.WithCancel(context.Background())
		defer done()
		schs, e := schRepo.ForTag("main").GetAll(ctx)
		if e != nil {
			clog.SendclogRPC(clog.ClogRPC{
				Event:   constant.ClogEventError,
				Level:   clog.ERROR,
				Title:   "Routine - Scheduler Error",
				Message: e.Error(),
			}, clog.LogDiscord)
			return
		}

		for _, sch := range schs {
			if lastUpdate, ok := scheduledAt[sch.Code]; ok {
				if lastUpdate != nil && sch.UpdatedAt != nil {
					if lastUpdate.Equal(*sch.UpdatedAt) {
						continue
					}
				}
			}

			_ = s.RemoveByTag(sch.Code)

			if strings.TrimSpace(sch.Cron) != "" && sch.IsActive > 0 {
				if !gron.IsValid(sch.Cron) {
					clog.SendclogRPC(clog.ClogRPC{
						Event:   constant.ClogEventError,
						Level:   clog.ERROR,
						Title:   fmt.Sprintf("Routine - Invalid Cron Expression for ID %d", sch.ID),
						Message: fmt.Sprintf("Tag : %s | Code : %s | Expr: %s", sch.Tag, sch.Code, sch.Cron),
					}, clog.LogDiscord)
					continue
				}

				// Handle different scheduler codes
				switch sch.Code {
				case "LOGCLEAN":
					_, _ = s.Tag(sch.Code).CronWithSeconds(sch.Cron).Do(func() {
						fmt.Printf("Executing scheduled task: %s - %s\n", sch.Code, sch.Name)
						// Add your log cleaning logic here
					})
				case "TRXPRC":
					_, _ = s.Tag(sch.Code).CronWithSeconds(sch.Cron).Do(func() {
						fmt.Printf("Executing scheduled task: %s - %s\n", sch.Code, sch.Name)
						// Add your transaction processing logic here
					})
				case "TRXCOM":
					_, _ = s.Tag(sch.Code).CronWithSeconds(sch.Cron).Do(func() {
						fmt.Printf("Executing scheduled task: %s - %s\n", sch.Code, sch.Name)
						// Add your transaction completion logic here
					})
				case "CLTINQPRC":
					_, _ = s.Tag(sch.Code).CronWithSeconds(sch.Cron).Do(func() {
						fmt.Printf("Executing scheduled task: %s - %s\n", sch.Code, sch.Name)
						// Add your client inquiry processing logic here
					})
				case "CLTINQRTR":
					_, _ = s.Tag(sch.Code).CronWithSeconds(sch.Cron).Do(func() {
						fmt.Printf("Executing scheduled task: %s - %s\n", sch.Code, sch.Name)
						// Add your client inquiry retry logic here
					})
				case "CLTINQAPN":
					_, _ = s.Tag(sch.Code).CronWithSeconds(sch.Cron).Do(func() {
						fmt.Printf("Executing scheduled task: %s - %s\n", sch.Code, sch.Name)
						// Add your client inquiry approval notify logic here
					})
				case "JNLPRC":
					_, _ = s.Tag(sch.Code).CronWithSeconds(sch.Cron).Do(func() {
						fmt.Printf("Executing scheduled task: %s - %s\n", sch.Code, sch.Name)
						// Add your journal processing logic here
					})
				case "ADJSPRC":
					_, _ = s.Tag(sch.Code).CronWithSeconds(sch.Cron).Do(func() {
						fmt.Printf("Executing scheduled task: %s - %s\n", sch.Code, sch.Name)
						// Add your adjustment processing logic here
					})
				case "NAVPRC":
					_, _ = s.Tag(sch.Code).CronWithSeconds(sch.Cron).Do(func() {
						fmt.Printf("Executing scheduled task: %s - %s\n", sch.Code, sch.Name)
						// Add your NAV processing logic here
					})
				case "PRDMARKPRC":
					_, _ = s.Tag(sch.Code).CronWithSeconds(sch.Cron).Do(func() {
						fmt.Printf("Executing scheduled task: %s - %s\n", sch.Code, sch.Name)
						// Add your product mark price update logic here
					})
				default:
					clog.SendclogRPC(clog.ClogRPC{
						Event:   constant.ClogEventWarning,
						Level:   clog.WARNING,
						Title:   fmt.Sprintf("Routine - Unknown Scheduler Code for ID %d", sch.ID),
						Message: fmt.Sprintf("Tag : %s | Code : %s | Expr: %s", sch.Tag, sch.Code, sch.Cron),
					}, clog.LogDiscord)
				}

				scheduledAt[sch.Code] = sch.UpdatedAt
			}
		}
	})

	s.StartBlocking()
}
