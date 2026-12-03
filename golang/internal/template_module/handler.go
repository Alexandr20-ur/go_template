package template_module

import (
	"ecommerce/internal/response"
	"ecommerce/internal/template_module/domain" // TODO: поправь путь импорта
	"ecommerce/pkg/log"
	"encoding/json"
	"net/http"
)

type Handler struct {
	logger  *log.Logger
	service *Service
}

func NewHandler(logger *log.Logger, service *Service) *Handler {
	return &Handler{logger, service}
}

func (h *Handler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var form domain.EntityForm
	var resp response.ProductResponse // TODO: замени на универсальный response (например, response.BaseResponse)

	err := json.NewDecoder(r.Body).Decode(&form)
	if err != nil {
		resp.Err = "Failed to parse body: " + err.Error()
		h.logger.Error(resp.Err)
		response.WriteJson(w, http.StatusBadRequest, resp)
		return
	}

	// TODO: добавить валидацию полей (например, через go-playground/validator)
	if err := h.service.Create(r.Context(), &form); err != nil {
		resp.Err = "Failed to create entity"
		h.logger.Error(resp.Err)
		response.WriteJson(w, http.StatusInternalServerError, resp)
		return
	}

	response.WriteJson(w, http.StatusOK, resp)
}

func (h *Handler) UpdateHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: реализовать
}

func (h *Handler) DeleteHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: реализовать
}

func (h *Handler) GetAllHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: реализовать
}

func (h *Handler) ShowHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: реализовать
}
