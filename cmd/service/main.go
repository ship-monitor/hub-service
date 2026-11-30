package main

import (
	"fmt"
	"os"

	"github.com/ship-monitor/hub-service/internal/config"
	"github.com/ship-monitor/hub-service/internal/di"
	"github.com/ship-monitor/hub-service/internal/logger"
	"github.com/ship-monitor/hub-service/pkg"
	"go.uber.org/zap"
)

//nolint:gochecknoglobals
var (
	name    = "hub-service"
	version = "dev"
	commit  = ""
	date    = ""
)

func main() {
	software := pkg.Software{
		Name:    name,
		Version: version,
		Commit:  commit,
		Date:    date,
	}

	conf := config.New(software)

	logger, err := logger.New("HUB")
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: New logger: %s\n", err.Error())
		os.Exit(1)
	}

	logger.Info("Swag", zap.String("software", software.LongString()))

	di.NewApp(&conf, logger).Run()
}
