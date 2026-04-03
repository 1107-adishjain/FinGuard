package app

import (
	"github.com/1107-adishjain/finguard/pkg/config"
	"gorm.io/gorm"
)

// Application holds all application-level dependencies.
type Application struct {
	Config *config.Config
	DB     *gorm.DB
}

// New creates and returns a new Application instance.
func New(config *config.Config, db *gorm.DB) *Application {
	return &Application{
		Config: config,
		DB:     db,
	}
}
