package hanlderHttp

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/overiss/vectovm-mapi/internal/model"
)

type ReadyChecker interface {
	Ready() error
}

type HealthHandler struct {
	version string
	ready   ReadyChecker
}

func NewHealthHandler(version string, ready ReadyChecker) *HealthHandler {
	return &HealthHandler{version: version, ready: ready}
}

// Liveness godoc
// @Summary      Liveness probe
// @Description  Returns 200 when the process is running. Does not check external dependencies.
// @Tags         health
// @Produce      json
// @Success      200 {object} model.LivenessResponse
// @Router       /healthz [get]
func (h *HealthHandler) Liveness(c *gin.Context) {
	c.JSON(http.StatusOK, model.LivenessResponse{
		Status:  "ok",
		Version: h.version,
	})
}

// Readiness godoc
// @Summary      Readiness probe
// @Description  Returns 200 when the service can accept traffic (mapi-vault is writable and Cassandra is reachable).
// @Tags         health
// @Produce      json
// @Success      200 {object} model.ReadinessResponse
// @Failure      503 {object} model.NotReadyResponse
// @Router       /readyz [get]
func (h *HealthHandler) Readiness(c *gin.Context) {
	if h.ready != nil {
		if err := h.ready.Ready(); err != nil {
			c.JSON(http.StatusServiceUnavailable, model.NotReadyResponse{
				Status: "not_ready",
				Error:  err.Error(),
			})
			return
		}
	}

	c.JSON(http.StatusOK, model.ReadinessResponse{Status: "ready"})
}
