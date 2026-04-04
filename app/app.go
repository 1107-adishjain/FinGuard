package app

import (
	"github.com/1107-adishjain/finguard/pkg/config"
	"gorm.io/gorm"
)

type Application struct {
	Config *config.Config
	DB     *gorm.DB
}

func New(config *config.Config, db *gorm.DB) *Application {
	return &Application{
		Config: config,
		DB:     db,
	}
}
