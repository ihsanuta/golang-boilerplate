package wire

import (
	"database/sql"

	"github.com/ihsanuta/golang-boilerplate/internal/infrastructure/config"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type Application struct {
	Echo   *echo.Echo
	DB     *sql.DB
	Logger *zap.Logger
	Config *config.Config
}

func NewApplication(
	e *echo.Echo,
	db *sql.DB,
	logger *zap.Logger,
	config *config.Config,
) *Application {
	return &Application{
		Echo:   e,
		DB:     db,
		Logger: logger,
		Config: config,
	}
}
