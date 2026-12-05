package config

import (
	"github.com/caarlos0/env/v11"

	httpserver "github.com/pre-deploy/bff-service/internal/transport/http"
	userserviceclient "github.com/pre-deploy/bff-service/internal/transport/http/downstream"
)

type Config struct {
	HTTP_SERVER httpserver.Config        `envPrefix:"HTTP_SERVER"`
	USERSERVICE userserviceclient.Config `envPrefix:"USERSERVICE"`
}

func MustLoad() (Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return cfg, err
	}

	return cfg, nil
}
