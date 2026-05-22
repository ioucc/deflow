package api

import (
	"deflow/backend/internal/workflow"
	"github.com/gin-gonic/gin"
)

func NewRouter(service *workflow.Service) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(RecoveryMiddleware(), CORSMiddleware(), RequestLogger(), LocalActorMiddleware())
	h := NewHandlers(service)
	r.GET("/healthz", h.Health)

	api := r.Group("/api")
	api.POST("/llm/chat/completions", h.ProxyLLMChatCompletions)
	api.GET("/workflows", h.ListWorkflows)
	api.POST("/workflows", h.CreateWorkflow)
	api.GET("/workflows/:workflow_id", h.GetWorkflow)
	api.DELETE("/workflows/:workflow_id", h.ArchiveWorkflow)
	api.PUT("/workflows/:workflow_id/draft", h.SaveDraft)
	return r
}
