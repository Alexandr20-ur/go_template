package app

import (
	"ecommerce/internal/http"
	"ecommerce/internal/template_module"
	"ecommerce/pkg/log"
)

func newHandlers(services *Services, logger *log.Logger) *http.Handlers {
	return &http.Handlers{
		TemplateModule: template_module.NewHandler(logger, services.TemplateModule),
	}
}
