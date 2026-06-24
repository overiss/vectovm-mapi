package hanlderHttp

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/overiss/vectovm-mapi/internal/job"
	"github.com/overiss/vectovm-mapi/internal/model"
	"github.com/overiss/vectovm-mapi/internal/service/datanode"
)

type DatanodeHandler struct {
	service *datanode.Service
}

func NewDatanodeHandler(service *datanode.Service) *DatanodeHandler {
	return &DatanodeHandler{service: service}
}

// Create godoc
// @Summary      Create datanode
// @Description  Enqueues asynchronous provisioning of a user datanode VM (installs prerequisites, stores SSH credentials in mapi-vault).
// @Tags         datanode
// @Accept       json
// @Produce      json
// @Param        request body model.CreateDatanodeRequest true "Datanode SSH credentials"
// @Success      202 {object} model.JobResponse
// @Failure      400 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Failure      503 {object} model.ErrorResponse
// @Security     BearerAuth
// @Router       /core/datanode/create [post]
func (h *DatanodeHandler) Create(c *gin.Context) {
	var req model.CreateDatanodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	jobID, err := h.service.EnqueueCreate(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, datanode.ErrQueueSaturated) {
			c.JSON(http.StatusServiceUnavailable, model.ErrorResponse{Error: "service is busy, retry later"})
			return
		}
		log.Printf("datanode create enqueue failed: %v", err)
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: "failed to enqueue datanode provisioning"})
		return
	}

	c.JSON(http.StatusAccepted, model.JobResponse{
		JobID:   jobID,
		Status:  job.StatusPending,
		Message: "datanode provisioning accepted",
	})
}

// DeployVault godoc
// @Summary      Deploy Vault on datanode
// @Description  Enqueues installation of HashiCorp Vault as a native systemd service on an existing datanode. Root token is stored in mapi-vault after success.
// @Tags         datanode
// @Accept       json
// @Produce      json
// @Param        request body model.DeployDatanodeVaultRequest true "Target datanode"
// @Success      202 {object} model.JobResponse
// @Failure      400 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Failure      503 {object} model.ErrorResponse
// @Security     BearerAuth
// @Router       /core/datanode/vault/deploy [post]
func (h *DatanodeHandler) DeployVault(c *gin.Context) {
	var req model.DeployDatanodeVaultRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	jobID, err := h.service.EnqueueDeployVault(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, datanode.ErrQueueSaturated) {
			c.JSON(http.StatusServiceUnavailable, model.ErrorResponse{Error: "service is busy, retry later"})
			return
		}
		log.Printf("datanode vault deploy enqueue failed: %v", err)
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: "failed to enqueue vault deployment"})
		return
	}

	c.JSON(http.StatusAccepted, model.JobResponse{
		JobID:   jobID,
		Status:  job.StatusPending,
		Message: "vault deployment accepted",
	})
}

// JobStatus godoc
// @Summary      Get job status
// @Description  Returns the current state of an asynchronous provisioning job.
// @Tags         datanode
// @Produce      json
// @Param        id path string true "Job ID"
// @Success      200 {object} model.JobStatusResponse
// @Failure      404 {object} model.ErrorResponse
// @Security     BearerAuth
// @Router       /core/datanode/jobs/{id} [get]
func (h *DatanodeHandler) JobStatus(c *gin.Context) {
	jobID := c.Param("id")
	job, ok := h.service.Jobs().Get(jobID)
	if !ok {
		c.JSON(http.StatusNotFound, model.ErrorResponse{Error: "job not found"})
		return
	}

	c.JSON(http.StatusOK, model.JobStatusResponse{Job: job})
}
