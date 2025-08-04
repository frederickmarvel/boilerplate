package config

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
	"github.com/spf13/viper"
	cfg "gitlab.com/hmcorp/earn-sdk/config"
	"gitlab.com/hmcorp/earn-sdk/vault"
	"google.golang.org/api/option"
)

func init() {
	if !strings.HasSuffix(os.Args[0], ".test") {
		viper.SetConfigFile(".env")
		viper.SetConfigType("dotenv")
		viper.AddConfigPath(".")
		err := viper.ReadInConfig()
		if err != nil {
			fmt.Println("Error reading config file:", err)
		}

		viper.SetConfigName("config")
		viper.SetConfigType("json")
		viper.AddConfigPath("/config/")
		viper.AddConfigPath(".")
		err = viper.MergeInConfig()
		if err != nil {
			// Only log if it's not a "file not found" error
			if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
				fmt.Println("Error reading config file:", err)
			}
		}
	} else {
		viper.SetConfigFile("../.test.env")
		viper.AddConfigPath(".")
		_ = viper.ReadInConfig()
	}
	/*
	** Load hardcoded SDK first
	** Load global credentials env from hashivault
	** Load global env from hashivault
	** Load service credentials env from hashivault
	** Load service env from hashivault
	** Load runtime env override if necessary
	 */
	loadSDK()
	loadOS()
	loadGSM()
	//readVaultGlobalCrEnv()
	//readVaultGlobalEnv()
	//readVaultCrEnv()
	//readVaultEnv()
	readRuntimeEnv()
}

func loadSDK() {
	cfg.Initialize()
}

func loadOS() {
	for _, s := range os.Environ() {
		a := strings.Split(s, "=")
		viper.Set(a[0], a[1])
	}
}

func readRuntimeEnv() {
	viper.SetDefault("STATUS_SERVICE", 92)
}

func readVaultEnv() {
	vault.InitVault(vault.VaultConfig{
		Address:    viper.GetString("VAULT_ADDRESS"),
		Token:      viper.GetString("VAULT_TOKEN"),
		MountPath:  viper.GetString("VAULT_MOUNT"),
		SecretPath: viper.GetString("VAULT_SECRET"),
	})
	envs := vault.GetAllEnv()

	for k, v := range envs {
		viper.Set(k, v)
	}
}

func readVaultCrEnv() {
	vault.InitVault(vault.VaultConfig{
		Address:    viper.GetString("VAULT_CR_ADDRESS"),
		Token:      viper.GetString("VAULT_CR_TOKEN"),
		MountPath:  viper.GetString("VAULT_CR_MOUNT"),
		SecretPath: viper.GetString("VAULT_CR_SECRET"),
	})
	envs := vault.GetAllEnv()

	for k, v := range envs {
		// fmt.Println(k, v)
		viper.Set(k, v)
	}
}

func readVaultGlobalEnv() {
	vault.InitVault(vault.VaultConfig{
		Address:    viper.GetString("VAULT_ADDRESS"),
		Token:      viper.GetString("VAULT_TOKEN"),
		MountPath:  viper.GetString("VAULT_MOUNT"),
		SecretPath: viper.GetString("VAULT_GLOBAL"),
	})
	envs := vault.GetAllEnv()

	for k, v := range envs {
		// fmt.Println(k, v)
		viper.Set(k, v)
	}
}

func readVaultGlobalCrEnv() {
	vault.InitVault(vault.VaultConfig{
		Address:    viper.GetString("VAULT_CR_ADDRESS"),
		Token:      viper.GetString("VAULT_CR_TOKEN"),
		MountPath:  viper.GetString("VAULT_CR_MOUNT"),
		SecretPath: viper.GetString("VAULT_GLOBAL_CR"),
	})
	envs := vault.GetAllEnv()

	for k, v := range envs {
		// fmt.Println(k, v)
		viper.Set(k, v)
	}
}

func loadGSM() {
	gsmResource := viper.GetString("GSM_RESOURCE")
	if gsmResource == "" {
		return
	}

	ctx := context.Background()

	gsm, e := secretmanager.NewClient(ctx, option.WithCredentialsFile(viper.GetString("GSA_JSON_PATH")))
	if e != nil {
		fmt.Printf("Load Google Secret Manager Error - Client: %s\n", e)
		return
	}

	secret, e := gsm.AccessSecretVersion(ctx, &secretmanagerpb.AccessSecretVersionRequest{
		Name: gsmResource,
	})
	if e != nil {
		fmt.Printf("Load Google Secret Manager Error - Get Secret: %s\n", e)
		return
	}

	var s map[string]any
	e = json.Unmarshal(secret.GetPayload().GetData(), &s)

	if e != nil {
		fmt.Printf("Load Google Secret Manager Error - Unmarshal: %s\n", e)
		return
	}

	count := 0
	for k, v := range s {
		viper.Set(k, v)
		count++
	}

	fmt.Printf("Google Secret Manager: %d keys loaded\n", count)
}
