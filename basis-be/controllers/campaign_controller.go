package controllers

import (
	"basis-be/common"
	"basis-be/models"
	"basis-be/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CampaignController struct {
	campaignService *services.CampaignService
}

func NewCampaignController(campaignService *services.CampaignService) *CampaignController {
	return &CampaignController{campaignService: campaignService}
}

func (ctrl *CampaignController) Create(c *gin.Context) {
	merchantID := c.Param("id")
	
	var campaign models.Campaign
	if err := c.ShouldBindJSON(&campaign); err != nil {
		common.Error(c, http.StatusBadRequest, "INVALID_INPUT", err.Error())
		return
	}
	
	campaign.MerchantID = merchantID

	if err := ctrl.campaignService.CreateCampaign(&campaign); err != nil {
		common.Error(c, http.StatusInternalServerError, "CAMPAIGN_CREATION_FAILED", err.Error())
		return
	}

	common.Success(c, campaign)
}

func (ctrl *CampaignController) Get(c *gin.Context) {
	id := c.Param("campaign_id") // changed to campaign_id to disambiguate from merchant_id in route
	
	campaign, err := ctrl.campaignService.GetCampaign(id)
	if err != nil {
		common.Error(c, http.StatusNotFound, "CAMPAIGN_NOT_FOUND", "Campaign not found")
		return
	}

	common.Success(c, campaign)
}

func (ctrl *CampaignController) List(c *gin.Context) {
	merchantID := c.Param("id")

	campaigns, err := ctrl.campaignService.ListCampaignsByMerchant(merchantID)
	if err != nil {
		common.Error(c, http.StatusInternalServerError, "CAMPAIGN_FETCH_FAILED", err.Error())
		return
	}

	common.Success(c, campaigns)
}

func (ctrl *CampaignController) Update(c *gin.Context) {
	id := c.Param("campaign_id")
	merchantID := c.Param("id")
	
	var campaign models.Campaign
	if err := c.ShouldBindJSON(&campaign); err != nil {
		common.Error(c, http.StatusBadRequest, "INVALID_INPUT", err.Error())
		return
	}
	campaign.ID = id
	campaign.MerchantID = merchantID

	if err := ctrl.campaignService.UpdateCampaign(&campaign); err != nil {
		common.Error(c, http.StatusInternalServerError, "CAMPAIGN_UPDATE_FAILED", err.Error())
		return
	}

	common.Success(c, campaign)
}

func (ctrl *CampaignController) Delete(c *gin.Context) {
	id := c.Param("campaign_id")
	
	if err := ctrl.campaignService.DeleteCampaign(id); err != nil {
		common.Error(c, http.StatusInternalServerError, "CAMPAIGN_DELETE_FAILED", err.Error())
		return
	}

	common.Success(c, gin.H{"message": "Campaign deleted successfully"})
}
