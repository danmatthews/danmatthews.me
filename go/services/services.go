package services

import (
	"context"
	"fmt"

	"app/graphein"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Content        *graphein.Catalog
	PerPage        int
	ManagePassword string
}

func New(env *config.Env, app *laravel.App) Services {
	content, err := graphein.LoadContent(app.Config().App.BasePath, string(app.Config().App.Env))
	if err != nil {
		panic(fmt.Errorf("load content: %w", err))
	}
	return Services{Content: content, PerPage: max(1, env.Int("GRAPHEIN_PER_PAGE", 10)), ManagePassword: env.String("MANAGE_PASSWORD", "")}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
