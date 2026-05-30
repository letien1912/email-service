package main

import (
	"github.com/letien1912/email-service/internal/bootstrap"
)

func main() {
	bootstrap.InitLogger("development")

	cfg := bootstrap.LoadConfig()

	bootstrap.InitLogger(cfg.App.Env)

	_ = cfg
}
