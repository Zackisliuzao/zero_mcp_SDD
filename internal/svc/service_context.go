// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"mcp-zero-test/internal/config"
	"mcp-zero-test/internal/db"
)

type ServiceContext struct {
	Config config.Config
	DB     *db.DB
}

func NewServiceContext(c config.Config) *ServiceContext {
	database, err := db.NewDB(c.MySQL)
	if err != nil {
		panic(err)
	}

	return &ServiceContext{
		Config: c,
		DB:     database,
	}
}
