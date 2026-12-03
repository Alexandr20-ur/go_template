package app

import (
	"ecommerce/internal/config"
	"ecommerce/internal/jwt"
	"ecommerce/internal/template_module"
	"ecommerce/pkg/log"
)

type Services struct {
	TemplateModule *template_module.Service
}

func newServices(repos *Repositories, cfg *config.Config, logger *log.Logger, jwtManager *jwt.JWTManager) *Services {
	return &Services{
		TemplateModule: template_module.NewService(repos.TemplateModule, logger),
	}
}
