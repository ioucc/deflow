package api

import (
	"log"
	"net/http"
	"time"

	"deflow/backend/internal/workflow"
	"github.com/gin-gonic/gin"
)

func LocalActorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("actor", workflow.DefaultActor)
		c.Set("workspace_id", workflow.DefaultWorkspaceID)
		c.Next()
	}
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, OpenAI-Organization, OpenAI-Project, X-API-Key")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		c.JSON(http.StatusInternalServerError, workflow.ErrorResponse{Code: "internal_error", Message: "internal server error"})
		c.Abort()
	})
}

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Printf("%s %s %d %s", c.Request.Method, c.Request.URL.Path, c.Writer.Status(), time.Since(start))
	}
}
