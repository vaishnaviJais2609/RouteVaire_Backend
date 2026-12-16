package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"RouteVaire/internal/dto"
	"RouteVaire/internal/services"
	"RouteVaire/pkg/apperror"
	"RouteVaire/pkg/response"

	"github.com/gin-gonic/gin"
)

type APIKeyHandler struct {
	service *services.APIKeyService
}

func NewAPIKeyHandler(service *services.APIKeyService) *APIKeyHandler {
	return &APIKeyHandler{service: service}
}

func (h *APIKeyHandler) Generate(c *gin.Context) {
	orgID, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || orgID == 0 {
		response.Error(c, http.StatusBadRequest, "invalid organization id")
		return
	}

	appID := strings.TrimSpace(c.Param("appId"))
	if appID == "" {
		response.Error(c, http.StatusBadRequest, "invalid application id")
		return
	}

	var req dto.GenerateAPIKeyRequest
	if !bindJSON(c, &req) {
		return
	}

	res, err := h.service.Generate(c.Request.Context(), c.GetUint("user_id"), uint(orgID), appID, req)
	switch {
	case errors.Is(err, apperror.ErrForbidden):
		response.Error(c, http.StatusForbidden, err.Error())
	case errors.Is(err, apperror.ErrOrgNotFound), errors.Is(err, apperror.ErrAppNotFound):
		response.Error(c, http.StatusNotFound, err.Error())
	case errors.Is(err, apperror.ErrAPIKeyNameTaken):
		response.Error(c, http.StatusConflict, err.Error())
	case err != nil:
		response.Error(c, http.StatusInternalServerError, "something went wrong")
	default:
		response.Success(c, http.StatusCreated, res)
	}
}
