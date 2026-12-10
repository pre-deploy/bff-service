package config

import (
	userserviceclient "github.com/pre-deploy/bff-service/internal/transport/http/downstream"
)

type App struct {
	UserService *userserviceclient.Client
}

func NewApp(userservicecfg userserviceclient.Config) (*App, error) {
	userservice, err := userserviceclient.NewClient(userservicecfg)
	if err != nil {
		return nil, err
	}
	return &App{
		UserService: userservice,
	}, nil
}
