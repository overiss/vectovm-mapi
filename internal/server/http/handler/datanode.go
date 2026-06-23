package hanlderHttp

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/overiss/vectovm-mapi/internal/model"
	"github.com/overiss/vectovm-mapi/internal/service/datanode"
)

type DatanodeHandler struct {
	service *datanode.Service
}

func NewDatanodeHandler(service *datanode.Service) *DatanodeHandler {
	return &DatanodeHandler{service: service}
}

func (h *DatanodeHandler) Create(c *gin.Context) {
	var req model.CreateDatanodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	if err := h.service.Create(c.Request.Context(), req); err != nil {
		log.Printf("datanode create failed: %v", err)
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: "failed to provision datanode"})
		return
	}

	c.JSON(http.StatusCreated, model.CreateDatanodeResponse{
		Status:  "ok",
		Message: "datanode provisioned: docker installed, ssh credentials stored in mapi-vault",
	})
}

func (h *DatanodeHandler) DeployVault(c *gin.Context) {
	var req model.DeployDatanodeVaultRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	if err := h.service.DeployVault(c.Request.Context(), req); err != nil {
		log.Printf("datanode vault deploy failed: %v", err)
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: "failed to deploy vault on datanode"})
		return
	}

	c.JSON(http.StatusCreated, model.DeployDatanodeVaultResponse{
		Status:  "ok",
		Message: "vault container started, root token stored in mapi-vault",
	})
}
