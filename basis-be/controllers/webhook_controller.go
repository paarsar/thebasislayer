package controllers

import (
	"basis-be/common"
	"basis-be/models"
	"basis-be/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type WebhookController struct {
	webhookService *services.WebhookService
}

func NewWebhookController(webhookService *services.WebhookService) *WebhookController {
	return &WebhookController{webhookService: webhookService}
}

func (ctrl *WebhookController) Create(c *gin.Context) {
	merchantID := c.Param("id")
	var webhook models.Webhook
	if err := c.ShouldBindJSON(&webhook); err != nil {
		common.Error(c, http.StatusBadRequest, "INVALID_INPUT", err.Error())
		return
	}
	webhook.MerchantID = merchantID

	if err := ctrl.webhookService.CreateWebhook(&webhook); err != nil {
		common.Error(c, http.StatusInternalServerError, "WEBHOOK_CREATION_FAILED", err.Error())
		return
	}

	common.Success(c, webhook)
}

func (ctrl *WebhookController) List(c *gin.Context) {
	merchantID := c.Param("id")
	webhooks, err := ctrl.webhookService.ListWebhooks(merchantID)
	if err != nil {
		common.Error(c, http.StatusInternalServerError, "WEBHOOK_FETCH_FAILED", err.Error())
		return
	}

	common.Success(c, webhooks)
}

func (ctrl *WebhookController) Update(c *gin.Context) {
	id := c.Param("webhook_id")
	var webhook models.Webhook
	if err := c.ShouldBindJSON(&webhook); err != nil {
		common.Error(c, http.StatusBadRequest, "INVALID_INPUT", err.Error())
		return
	}
	webhook.ID = id

	if err := ctrl.webhookService.UpdateWebhook(&webhook); err != nil {
		common.Error(c, http.StatusInternalServerError, "WEBHOOK_UPDATE_FAILED", err.Error())
		return
	}

	common.Success(c, webhook)
}

func (ctrl *WebhookController) Delete(c *gin.Context) {
	id := c.Param("webhook_id")
	if err := ctrl.webhookService.DeleteWebhook(id); err != nil {
		common.Error(c, http.StatusInternalServerError, "WEBHOOK_DELETE_FAILED", err.Error())
		return
	}

	common.Success(c, gin.H{"message": "Webhook deleted successfully"})
}
