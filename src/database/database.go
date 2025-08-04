package database

import (
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"
	"time"

	_ "gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/config"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/constant"

	mysqlD "github.com/go-sql-driver/mysql"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var db = newDB()

// var whDb = (*WhDB)(newWhDB())

func registerTLSConfig(tlsConfigKey string, certfile string, sslcert string, sslkey string) error {
	rootCertPool := x509.NewCertPool()
	pem, err := os.ReadFile(certfile)
	if err != nil {
		return err
	}
	if ok := rootCertPool.AppendCertsFromPEM(pem); !ok {
		return fmt.Errorf("failed to append PEM: %q", certfile)
	}

	tlsConfig := &tls.Config{
		RootCAs:            rootCertPool,
		InsecureSkipVerify: true,
	}
	if sslcert != "" && sslkey != "" {
		cert, err := tls.LoadX509KeyPair(sslcert, sslkey)
		if err != nil {
			return fmt.Errorf("failed to load x509 keypair: %w", err)
		}
		tlsConfig.Certificates = append(tlsConfig.Certificates, cert)
	}
	return mysqlD.RegisterTLSConfig(tlsConfigKey, tlsConfig)
}

func GetDB() *gorm.DB {
	return db
}

func newDB() (DB *gorm.DB) {
	host := viper.GetString("DB_HOST")
	port := viper.GetString("DB_PORT")
	user := viper.GetString("DB_USER")
	pass := viper.GetString("DB_PASS")
	name := viper.GetString("DB_NAME")
	tz := viper.GetString("DB_TIMEZONE")

	var dsn = ""
	if user != "" {
		dsn = dsn + user
	}
	if pass != "" {
		dsn = dsn + ":" + pass
	}
	if host != "" {
		dsn = dsn + "@tcp(" + host
		if port != "" {
			dsn = dsn + ":" + port + ")"
		} else {
			dsn = dsn + ")"
		}
	}
	if name != "" {
		dsn = dsn + "/" + name
	}
	dsn = dsn + "?parseTime=true&loc=" + url.QueryEscape(tz)

	if (viper.GetString("MODE") == "development" || viper.GetString("MODE") == "staging") && viper.GetString(constant.CA_CERT) != "" {
		tlsConfigKey := constant.TLS_VALUE
		err := registerTLSConfig(tlsConfigKey, viper.GetString(constant.CA_CERT), viper.GetString(constant.CLIENT_CERT), viper.GetString(constant.CLIENT_KEY))
		if err != nil {
			log.Panic(err)
		}
		dsn = dsn + fmt.Sprintf("&tls=%s", tlsConfigKey)
	}

	sqlDB, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Panic(err)
	}

	if viper.Get("MODE") == "production" || viper.Get("MODE") == "prod" {
		DB, err = gorm.Open(mysql.New(mysql.Config{
			DriverName: "mysql",
			Conn:       sqlDB,
		}), &gorm.Config{
			SkipDefaultTransaction: true,
			NamingStrategy:         schema.NamingStrategy{TablePrefix: viper.GetString("DB_PREFIX")},
			Logger:                 logger.Default.LogMode(logger.Error),
		})
	} else {
		DB, err = gorm.Open(mysql.New(mysql.Config{
			DriverName: "mysql",
			Conn:       sqlDB,
		}), &gorm.Config{
			SkipDefaultTransaction: true,
			NamingStrategy:         schema.NamingStrategy{TablePrefix: viper.GetString("DB_PREFIX")},
			Logger:                 logger.Default.LogMode(logger.Info),
		})
	}

	if err != nil {
		log.Panic(err)
	}

	DB.Set("gorm:auto_preload", true)
	DB.Session(&gorm.Session{
		AllowGlobalUpdate:    true,
		FullSaveAssociations: false,
	})

	sDB, _ := DB.DB()
	sDB.SetMaxOpenConns(10)
	sDB.SetMaxIdleConns(2)
	sDB.SetConnMaxIdleTime(1 * time.Minute)

	return
}

type WhDB gorm.DB

// func GetWhDB() *WhDB {
// 	return whDb
// }

// func newWhDB() (DB *gorm.DB) {
// 	host := viper.GetString("DB_WH_HOST")
// 	port := viper.GetString("DB_WH_PORT")
// 	user := viper.GetString("DB_WH_USER")
// 	pass := viper.GetString("DB_WH_PASS")
// 	name := viper.GetString("DB_WH_NAME")
// 	tz := viper.GetString("DB_WH_TIMEZONE")

// 	var dsn = ""
// 	if user != "" {
// 		dsn = dsn + user
// 	}
// 	if pass != "" {
// 		dsn = dsn + ":" + pass
// 	}
// 	if host != "" {
// 		dsn = dsn + "@tcp(" + host
// 		if port != "" {
// 			dsn = dsn + ":" + port + ")"
// 		} else {
// 			dsn = dsn + ")"
// 		}
// 	}
// 	if name != "" {
// 		dsn = dsn + "/" + name
// 	}
// 	dsn = dsn + "?parseTime=true&loc=" + url.QueryEscape(tz)

// 	if (viper.GetString("MODE") == "development" || viper.GetString("MODE") == "staging") && viper.GetString(constant.CA_CERT) != "" {
// 		tlsConfigKey := constant.TLS_VALUE
// 		err := registerTLSConfig(tlsConfigKey, viper.GetString(constant.CA_CERT), viper.GetString(constant.CLIENT_CERT), viper.GetString(constant.CLIENT_KEY))
// 		if err != nil {
// 			log.Panic(err)
// 		}
// 		dsn = dsn + fmt.Sprintf("&tls=%s", tlsConfigKey)
// 	}

// 	sqlDB, err := sql.Open("mysql", dsn)
// 	if err != nil {
// 		log.Panic(err)
// 	}

// 	if viper.Get("MODE") == "production" || viper.Get("MODE") == "prod" {
// 		DB, err = gorm.Open(mysql.New(mysql.Config{
// 			DriverName: "mysql",
// 			Conn:       sqlDB,
// 		}), &gorm.Config{
// 			SkipDefaultTransaction: true,
// 			NamingStrategy:         schema.NamingStrategy{TablePrefix: viper.GetString("DB_WH_PREFIX")},
// 			Logger:                 logger.Default.LogMode(logger.Error),
// 		})
// 	} else {
// 		DB, err = gorm.Open(mysql.New(mysql.Config{
// 			DriverName: "mysql",
// 			Conn:       sqlDB,
// 		}), &gorm.Config{
// 			SkipDefaultTransaction: true,
// 			NamingStrategy:         schema.NamingStrategy{TablePrefix: viper.GetString("DB_WH_PREFIX")},
// 			Logger:                 logger.Default.LogMode(logger.Info),
// 		})
// 	}

// 	if err != nil {
// 		log.Panic(err)
// 	}

// 	DB.Set("gorm:auto_preload", true)
// 	DB.Session(&gorm.Session{
// 		AllowGlobalUpdate:    true,
// 		FullSaveAssociations: false,
// 	})

// 	sDB, _ := DB.DB()
// 	sDB.SetMaxOpenConns(10)
// 	sDB.SetMaxIdleConns(2)
// 	sDB.SetConnMaxIdleTime(1 * time.Minute)

// 	return
// }
