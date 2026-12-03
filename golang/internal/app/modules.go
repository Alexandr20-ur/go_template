package app

import (
	myhttp "ecommerce/internal/http"
	"ecommerce/internal/template_module"
	"ecommerce/internal/transport"
)

type Modules struct {
	TemplateModule *template_module.Module
}

func newModules(h *myhttp.Handlers) *Modules {
	return &Modules{
		TemplateModule: template_module.NewModule(h.TemplateModule),
	}
}

func (m *Modules) All() []transport.Module {
	return []transport.Module{
		m.TemplateModule,
	}
}
