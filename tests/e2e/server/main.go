package main

import (
	"errors"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/bootstrap"
	"app/services"
	"app/tests/eettest"
)

func main() {
	opts := bootstrap.WithServices(func(env *config.Env, cfg *config.Config) (*services.Services, error) {
		if cfg.App.Env != config.Local && cfg.App.Env != config.Testing {
			return nil, errors.New("the browser test server requires a local or testing environment")
		}
		s, err := services.New(env, cfg)
		if err != nil {
			return nil, err
		}
		s.Eet = &eettest.Fake{}
		return s, nil
	})
	opts.Seeders = []laravel.Seeder{{Name: "sample", Run: sample}, {Name: "demo", Run: demo}}
	laravel.Run(opts)
}
