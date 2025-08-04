package migrations

import (
	"database/sql"
	"time"

	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/database"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/model/entity"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigration(upScheduler, downScheduler)
}

func upScheduler(tx *sql.Tx) error {
	// This code is executed when the migration is applied.
	db := database.GetDB()
	err := db.Set("gorm:table_options", TABLE_OPTIONS).AutoMigrate(&entity.Scheduler{})
	if err != nil {
		return err
	}

	nwTime := time.Now()
	db.Create([]*entity.Scheduler{
		{
			Tag:         "main",
			Code:        "LOGCLEAN",
			Name:        "Clean old Log",
			Description: "Clean old log with SDK Service",
			Cron:        "0 0 0 * * *",
			CronBackup:  "0 0 0 * * *",
			Activable: entity.Activable{
				IsActive:    1,
				ActivatedAt: &nwTime,
			},
		},
		{
			Tag:         "main",
			Code:        "TRXPRC",
			Name:        "Transaction Process",
			Description: "Transaction Process",
			Cron:        "*/30 * * * * *",
			CronBackup:  "*/30 * * * * *",
			Activable: entity.Activable{
				IsActive:    1,
				ActivatedAt: &nwTime,
			},
		},
		{
			Tag:         "main",
			Code:        "TRXCOM",
			Name:        "Transaction Complete",
			Description: "Transaction Complete",
			Cron:        "15,45 * * * * *",
			CronBackup:  "15,45 * * * * *",
			Activable: entity.Activable{
				IsActive:    1,
				ActivatedAt: &nwTime,
			},
		},
		{
			Tag:         "main",
			Code:        "CLTINQPRC",
			Name:        "Inquiry Client Process",
			Description: "Inquiry Client Process",
			Cron:        "0 */3 * * * *",
			CronBackup:  "0 */3 * * * *",
			Activable: entity.Activable{
				IsActive:    1,
				ActivatedAt: &nwTime,
			},
		},
		{
			Tag:         "main",
			Code:        "CLTINQRTR",
			Name:        "Inquiry Client Retry",
			Description: "Inquiry Client Retry",
			Cron:        "0 */5 * * * *",
			CronBackup:  "0 */5 * * * *",
			Activable: entity.Activable{
				IsActive:    1,
				ActivatedAt: &nwTime,
			},
		},
		{
			Tag:         "main",
			Code:        "CLTINQAPN",
			Name:        "Inquiry Client Approval Notify",
			Description: "Inquiry Client Approval Notify",
			Cron:        "0 */15 * * * *",
			CronBackup:  "0 */15 * * * *",
			Activable: entity.Activable{
				IsActive:    1,
				ActivatedAt: &nwTime,
			},
		},
		{
			Tag:         "main",
			Code:        "JNLPRC",
			Name:        "Journal Process",
			Description: "Journal Process",
			Cron:        "*/30 * * * * *",
			CronBackup:  "*/30 * * * * *",
			Activable: entity.Activable{
				IsActive:    1,
				ActivatedAt: &nwTime,
			},
		},
		{
			Tag:         "main",
			Code:        "ADJSPRC",
			Name:        "Adjustment Process",
			Description: "Adjustment Process",
			Cron:        "*/30 * * * * *",
			CronBackup:  "*/30 * * * * *",
			Activable: entity.Activable{
				IsActive:    1,
				ActivatedAt: &nwTime,
			},
		},
		{
			Tag:         "main",
			Code:        "NAVPRC",
			Name:        "NAV Change Process",
			Description: "Nav Change Process",
			Cron:        "*/30 * * * * *",
			CronBackup:  "*/30 * * * * *",
			Activable: entity.Activable{
				IsActive:    1,
				ActivatedAt: &nwTime,
			},
		},
		{
			Tag:         "main",
			Code:        "PRDMARKPRC",
			Name:        "Product Update Mark Price",
			Description: "Product Update Mark Price",
			Cron:        "0 0 8 * * *",
			CronBackup:  "0 0 8 * * *",
			Activable: entity.Activable{
				IsActive:    1,
				ActivatedAt: &nwTime,
			},
		},
	})

	return nil
}

func downScheduler(tx *sql.Tx) error {
	// This code is executed when the migration is rolled back.
	db := database.GetDB()
	err := db.Migrator().DropTable(&entity.Scheduler{})
	if err != nil {
		return err
	}
	return nil
}
