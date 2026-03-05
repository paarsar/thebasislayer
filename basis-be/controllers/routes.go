package controllers

import (
	"basis-be/middleware"
	"basis-be/models"
	"basis-be/services"

	"github.com/gin-gonic/gin"
)

// Registry holds all initialized controllers
type Registry struct {
	Auth     *AuthController
	Merchant *MerchantController
	APIKey   *APIKeyController
	Webhook  *WebhookController
	Customer *CustomerController
	Campaign *CampaignController
}

// InitializeControllers creates and returns a new Controller Registry
func InitializeControllers(svcs *services.Registry) *Registry {
	return &Registry{
		Auth:     NewAuthController(svcs.Auth),
		Merchant: NewMerchantController(svcs.Merchant),
		APIKey:   NewAPIKeyController(svcs.APIKey),
		Webhook:  NewWebhookController(svcs.Webhook),
		Customer: NewCustomerController(svcs.Customer),
		Campaign: NewCampaignController(svcs.Campaign),
	}
}

// RegisterRoutes maps all API endpoints to their respective controllers
func RegisterRoutes(r *gin.Engine, ctrlReg *Registry, jwtSecret string) {
	// Serve uploaded files directly from the environment directory
	r.Static("/images", "../environment")

	// Define Auth Exclusions
	exclusions := []middleware.AuthExclusion{
		{Method: "POST", Path: "/v1/auth/register"},
		{Method: "POST", Path: "/v1/auth/login"},
		{Method: "GET", Path: "/v1/public/merchants/branding/*"},
		{Method: "GET", Path: "/images/*"}, // Allow unauthenticated access to images
	}

	v1 := r.Group("/v1")
	v1.Use(middleware.AuthMiddleware(jwtSecret, exclusions))
	{
		// Public Routes
		public := v1.Group("/public")
		{
			public.GET("/merchants/branding/:slug", ctrlReg.Merchant.GetBrandingBySlug)
		}

		// Auth Routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", ctrlReg.Auth.Register)
			auth.POST("/login", ctrlReg.Auth.Login)
			auth.GET("/me", func(c *gin.Context) {
				user, _ := middleware.GetAPIUser(c)
				c.JSON(200, gin.H{"payload": user, "error": []interface{}{}})
			})
		}

		// User Routes
		users := v1.Group("/users/:id")
		{
			users.GET("", ctrlReg.Auth.GetUser)
			users.PUT("", ctrlReg.Auth.UpdateUser)
			users.PUT("/password", ctrlReg.Auth.ChangePassword)
		}

		// Merchant Administrative Routes (Basis Ops Only)
		merchantsOps := v1.Group("/merchants")
		merchantsOps.Use(middleware.RoleMiddleware(models.UserTypeBasisOps))
		{
			merchantsOps.POST("", ctrlReg.Merchant.Create)
			merchantsOps.GET("", ctrlReg.Merchant.List)
		}

		// Merchant Management Routes (Basis Ops or Merchant Admin)
		merchantsAdmin := v1.Group("/merchants/:id")
		merchantsAdmin.Use(middleware.RoleMiddleware(models.UserTypeBasisOps, models.UserTypeMerchantAdmin))
		{
			merchantsAdmin.GET("", ctrlReg.Merchant.Get)
			merchantsAdmin.PUT("", ctrlReg.Merchant.Update)
			merchantsAdmin.DELETE("", ctrlReg.Merchant.Delete)
			
			// Admins
			merchantsAdmin.GET("/admins", ctrlReg.Auth.ListAdmins)
			
			// Logo Upload
			merchantsAdmin.POST("/logo", ctrlReg.Merchant.UploadLogo)

			// Campaigns
			merchantsAdmin.POST("/campaigns", ctrlReg.Campaign.Create)
			merchantsAdmin.GET("/campaigns", ctrlReg.Campaign.List)
			merchantsAdmin.GET("/campaigns/:campaign_id", ctrlReg.Campaign.Get)
			merchantsAdmin.PUT("/campaigns/:campaign_id", ctrlReg.Campaign.Update)
			merchantsAdmin.DELETE("/campaigns/:campaign_id", ctrlReg.Campaign.Delete)

			// Integration Sub-routes
			merchantsAdmin.POST("/keys", ctrlReg.APIKey.Create)
			merchantsAdmin.GET("/keys", ctrlReg.APIKey.List)
			merchantsAdmin.DELETE("/keys/:key_id", ctrlReg.APIKey.Revoke)

			merchantsAdmin.POST("/webhooks", ctrlReg.Webhook.Create)
			merchantsAdmin.GET("/webhooks", ctrlReg.Webhook.List)
			merchantsAdmin.PUT("/webhooks/:webhook_id", ctrlReg.Webhook.Update)
			merchantsAdmin.DELETE("/webhooks/:webhook_id", ctrlReg.Webhook.Delete)

			// Customer Routes
			merchantsAdmin.POST("/customers", ctrlReg.Customer.Create)
			merchantsAdmin.GET("/customers", ctrlReg.Customer.List)
			merchantsAdmin.GET("/customers/:customer_id", ctrlReg.Customer.Get)
			merchantsAdmin.PUT("/customers/:customer_id", ctrlReg.Customer.Update)
			merchantsAdmin.DELETE("/customers/:customer_id", ctrlReg.Customer.Delete)
		}
	}
}
