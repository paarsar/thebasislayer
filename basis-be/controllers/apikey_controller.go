package controllers

import (
	"basis-be/common"
	"basis-be/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type APIKeyController struct {
	apiKeyService *services.APIKeyService
}

func NewAPIKeyController(apiKeyService *services.APIKeyService) *APIKeyController {
	return &APIKeyController{apiKeyService: apiKeyService}
}

func (ctrl *APIKeyController) Create(c *gin.Context) {
	merchantID := c.Param("id")
	var body struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		common.Error(c, http.StatusBadRequest, "INVALID_INPUT", err.Error())
		return
	}

	id, secret, err := ctrl.apiKeyService.CreateKey(merchantID, body.Name, body.Description)
	if err != nil {
		common.Error(c, http.StatusInternalServerError, "KEY_CREATION_FAILED", err.Error())
		return
	}

	common.Success(c, gin.H{
		"id":     id,
		"secret": secret, // Raw secret returned only once
	})
}

func (ctrl *APIKeyController) List(c *gin.Context) {
	merchantID := c.Param("id")
	keys, err := ctrl.apiKeyService.ListKeys(merchantID)
	if err != nil {
		common.Error(c, http.StatusInternalServerError, "KEY_FETCH_FAILED", err.Error())
		return
	}

	common.Success(c, keys)
}

func (ctrl *APIKeyController) Revoke(c *gin.Context) {
	keyID := c.Param("key_id")
	if err := ctrl.apiKeyService.RevokeKey(keyID); err != nil {
		common.Error(c, http.StatusInternalServerError, "KEY_REVOCATION_FAILED", err.Error())
		return
	}

	common.Success(c, gin.H{"message": "API key revoked successfully"})
}
