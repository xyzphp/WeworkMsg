package main

import (
	"github.com/joho/godotenv"
	"log"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port     string
	DebugLog bool

	CorpId     string
	CorpSecret string

	RsaPrivateKey string
}

var Cfg *Config

func loadConfig() error {
	Cfg = &Config{}

	err := godotenv.Load()
	if err == nil {
		Cfg.Port = os.Getenv("PORT")
		Cfg.DebugLog = parseBool(os.Getenv("DEBUG_LOG"))

		Cfg.CorpId = os.Getenv("CORP_ID")
		Cfg.CorpSecret = os.Getenv("CORP_SECRET")

		b, err := os.ReadFile("./private_key.pem")
		if err != nil {
			log.Printf("err: %+v", err)
			return err
		}

		Cfg.RsaPrivateKey = string(b)
	} else {
		return err
	}

	return nil
}

func parseBool(value string) bool {
	enabled, err := strconv.ParseBool(strings.TrimSpace(value))
	return err == nil && enabled
}
