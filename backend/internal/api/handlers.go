package api

import (
	"errors"
	"net/http"

	"deflow/backend/internal/workflow"
	"github.com/gin-gonic/gin"
)

type Handlers struct {
	service *workflow.Service
}

func NewHandlers(service *workflow.Service) *Handlers {
	return &Handlers{service: service}
}

func (h *Handlers) Health(c *gin.Context) {
	c.JSON(http.StatusOK, workflow.HealthResponse{Status: "ok"})
}

func (h *Handlers) CreateWorkflow(c *gin.Context) {
	var req workflow.CreateWorkflowRequest
	if !bind(c, &req) {
		return
	}
	wf, err := h.service.CreateWorkflow(c.Request.Context(), req)
	respond(c, http.StatusCreated, wf, err)
}

func (h *Handlers) ListWorkflows(c *gin.Context) {
	items, err := h.service.ListWorkflows(c.Request.Context())
	respond(c, http.StatusOK, gin.H{"items": items}, err)
}

func (h *Handlers) GetWorkflow(c *gin.Context) {
	item, err := h.service.GetWorkflow(c.Request.Context(), c.Param("workflow_id"))
	respond(c, http.StatusOK, item, err)
}

func (h *Handlers) ArchiveWorkflow(c *gin.Context) {
	err := h.service.ArchiveWorkflow(c.Request.Context(), c.Param("workflow_id"))
	if err != nil {
		respond(c, http.StatusOK, nil, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handlers) SaveDraft(c *gin.Context) {
	var req workflow.SaveDraftRequest
	if !bind(c, &req) {
		return
	}
	draft, err := h.service.SaveDraft(c.Request.Context(), c.Param("workflow_id"), req)
	respond(c, http.StatusOK, draft, err)
}

func bind(c *gin.Context, target any) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		c.JSON(http.StatusBadRequest, workflow.ErrorResponse{Code: "bad_request", Message: err.Error()})
		return false
	}
	return true
}

func respond(c *gin.Context, status int, body any, err error) {
	if err == nil {
		c.JSON(status, body)
		return
	}
	switch {
	case errors.Is(err, workflow.ErrNotFound):
		c.JSON(http.StatusNotFound, workflow.ErrorResponse{Code: "not_found", Message: "resource not found"})
	case errors.Is(err, workflow.ErrConflict):
		c.JSON(http.StatusConflict, workflow.ErrorResponse{Code: "revision_conflict", Message: "draft revision conflict"})
	case errors.Is(err, workflow.ErrInvalid):
		c.JSON(http.StatusBadRequest, workflow.ErrorResponse{Code: "invalid_request", Message: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, workflow.ErrorResponse{Code: "internal_error", Message: err.Error()})
	}
}
