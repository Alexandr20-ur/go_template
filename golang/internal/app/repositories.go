package app

import (
	"ecommerce/internal/template_module"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repositories struct {
	TemplateModule *template_module.Repository
}

func newRepositories(pool *pgxpool.Pool) *Repositories {
	return &Repositories{
		TemplateModule: template_module.NewRepository(pool),
	}
}
