package controllers

import (
	"basis-be/common"
	"basis-be/models"
	"basis-be/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	authService *services.AuthService
}

func NewAuthController(authService *services.AuthService) *AuthController {
	return &AuthController{authService: authService}
}

func (ctrl *AuthController) Register(c *gin.Context) {
	var body struct {
		Email      string `json:"email" binding:"required,email"`
		Password   string `json:"password" binding:"required,min=8"`
		FirstName  string `json:"first_name"`
		LastName   string `json:"last_name"`
		Type       string `json:"type" binding:"required"` // basis_ops or merchant_admin
		MerchantID *string `json:"merchant_id"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		common.Error(c, http.StatusBadRequest, "INVALID_INPUT", err.Error())
		return
	}

	user := &models.User{
		Email:      body.Email,
		FirstName:  body.FirstName,
		LastName:   body.LastName,
		Type:       models.UserType(body.Type),
		MerchantID: body.MerchantID,
	}

	if err := ctrl.authService.Register(user, body.Password); err != nil {
		common.Error(c, http.StatusInternalServerError, "REGISTRATION_FAILED", err.Error())
		return
	}

	common.Success(c, user)
}

func (ctrl *AuthController) Login(c *gin.Context) {
	var body struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		common.Error(c, http.StatusBadRequest, "INVALID_INPUT", err.Error())
		return
	}

	token, user, err := ctrl.authService.Login(body.Email, body.Password)
	if err != nil {
		common.Error(c, http.StatusUnauthorized, "LOGIN_FAILED", err.Error())
		return
	}

	common.Success(c, gin.H{
		"token": token,
		"user":  user,
	})
}

func (ctrl *AuthController) ListAdmins(c *gin.Context) {
	merchantID := c.Param("id")

	admins, err := ctrl.authService.GetMerchantAdmins(merchantID)
	if err != nil {
		common.Error(c, http.StatusInternalServerError, "ADMIN_FETCH_FAILED", err.Error())
		return
	}

	common.Success(c, admins)
}
