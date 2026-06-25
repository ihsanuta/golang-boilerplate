//go:build wireinject

package wire

import (
	"github.com/google/wire"

	"github.com/ihsanuta/golang-boilerplate/internal/infrastructure/config"
	"github.com/ihsanuta/golang-boilerplate/internal/infrastructure/database"
	"github.com/ihsanuta/golang-boilerplate/internal/infrastructure/logger"
)

func InitializeApplication() (*Application, error) {
	wire.Build(
		config.NewConfig,
		logger.NewLogger,
		database.NewDB,

		NewEcho,
		NewApplication,
	)

	return nil, nil
}
