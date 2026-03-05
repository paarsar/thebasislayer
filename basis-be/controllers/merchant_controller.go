package controllers

import (
	"basis-be/common"
	"basis-be/models"
	"basis-be/services"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

type MerchantController struct {
	merchantService *services.MerchantService
}

func NewMerchantController(merchantService *services.MerchantService) *MerchantController {
	return &MerchantController{merchantService: merchantService}
}

func (ctrl *MerchantController) UploadLogo(c *gin.Context) {
	id := c.Param("id")

	// Get the merchant to ensure they exist
	merchant, err := ctrl.merchantService.GetMerchant(id)
	if err != nil {
		common.Error(c, http.StatusNotFound, "MERCHANT_NOT_FOUND", "Merchant not found")
		return
	}

	// Retrieve the uploaded file
	file, err := c.FormFile("logo")
	if err != nil {
		common.Error(c, http.StatusBadRequest, "INVALID_UPLOAD", "Failed to get logo file")
		return
	}

	// Create the directory structure: ../environment/{merchant_id}/logo/
	uploadDir := filepath.Join("..", "environment", id, "logo")
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		common.Error(c, http.StatusInternalServerError, "DIRECTORY_CREATION_FAILED", "Could not create directory to save logo")
		return
	}

	// Save the file
	filename := filepath.Base(file.Filename)
	savePath := filepath.Join(uploadDir, filename)
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		common.Error(c, http.StatusInternalServerError, "FILE_SAVE_FAILED", "Could not save uploaded file")
		return
	}

	// Update the merchant record with the new logo URL
	logoURL := fmt.Sprintf("/images/%s/logo/%s", id, filename)
	merchant.LogoURL = logoURL

	if err := ctrl.merchantService.UpdateMerchant(merchant); err != nil {
		common.Error(c, http.StatusInternalServerError, "MERCHANT_UPDATE_FAILED", "Failed to update merchant with logo URL")
		return
	}

	common.Success(c, merchant)
}

func (ctrl *MerchantController) Create(c *gin.Context) {
	var merchant models.Merchant
	if err := c.ShouldBindJSON(&merchant); err != nil {
		common.Error(c, http.StatusBadRequest, "INVALID_INPUT", err.Error())
		return
	}

	if err := ctrl.merchantService.CreateMerchant(&merchant); err != nil {
		common.Error(c, http.StatusInternalServerError, "MERCHANT_ONBOARDING_FAILED", err.Error())
		return
	}

	common.Success(c, merchant)
}

func (ctrl *MerchantController) Get(c *gin.Context) {
	id := c.Param("id")
	merchant, err := ctrl.merchantService.GetMerchant(id)
	if err != nil {
		common.Error(c, http.StatusNotFound, "MERCHANT_NOT_FOUND", "Merchant not found")
		return
	}

	common.Success(c, merchant)
}

func (ctrl *MerchantController) GetBrandingBySlug(c *gin.Context) {
	slug := c.Param("slug")
	merchant, err := ctrl.merchantService.GetMerchantBySlug(slug)
	if err != nil {
		common.Error(c, http.StatusNotFound, "MERCHANT_NOT_FOUND", "Merchant not found")
		return
	}

	// Assuming branding is stored as a JSON string
	common.Success(c, gin.H{"branding": merchant.Branding, "logo_url": merchant.LogoURL})
}

func (ctrl *MerchantController) List(c *gin.Context) {
	merchants, err := ctrl.merchantService.ListMerchants()
	if err != nil {
		common.Error(c, http.StatusInternalServerError, "MERCHANT_FETCH_FAILED", err.Error())
		return
	}

	common.Success(c, merchants)
}

func (ctrl *MerchantController) Update(c *gin.Context) {
	id := c.Param("id")
	var merchant models.Merchant
	if err := c.ShouldBindJSON(&merchant); err != nil {
		common.Error(c, http.StatusBadRequest, "INVALID_INPUT", err.Error())
		return
	}
	merchant.ID = id

	if err := ctrl.merchantService.UpdateMerchant(&merchant); err != nil {
		common.Error(c, http.StatusInternalServerError, "MERCHANT_UPDATE_FAILED", err.Error())
		return
	}

	common.Success(c, merchant)
}

func (ctrl *MerchantController) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := ctrl.merchantService.DeleteMerchant(id); err != nil {
		common.Error(c, http.StatusInternalServerError, "MERCHANT_DELETE_FAILED", err.Error())
		return
	}

	common.Success(c, gin.H{"message": "Merchant soft-deleted successfully"})
}
