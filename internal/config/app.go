package config

import (
	userserviceclient "github.com/pre-deploy/bff-service/internal/transport/http/downstream"
)

type App struct {
	UserService *userserviceclient.Client
}

func NewApp(userservicecfg userserviceclient.Config) *App {
	userservice, err := userserviceclient.NewClient(userservicecfg)
	if err != nil {

	}
	return &App{
		UserService: userservice,
	}
}
