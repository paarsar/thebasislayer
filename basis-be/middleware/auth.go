package middleware

import (
	"basis-be/common"
	"basis-be/models"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// APIUser represents the authenticated user injected into the context
type APIUser struct {
	UserID   string          `json:"user_id"`
	UserType models.UserType `json:"user_type"`
}

// AuthExclusion defines a method and path pattern to exclude from JWT check
type AuthExclusion struct {
	Method string
	Path   string // Supports * wildcard
}

// AuthMiddleware validates the JWT in the x-auth-id header
func AuthMiddleware(jwtSecret string, exclusions []AuthExclusion) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Check Exclusion List
		for _, exclusion := range exclusions {
			if strings.EqualFold(c.Request.Method, exclusion.Method) {
				// Convert wildcard * to regex .*
				pattern := strings.ReplaceAll(exclusion.Path, "*", ".*")
				matched, _ := regexp.MatchString("^"+pattern+"$", c.Request.URL.Path)
				if matched {
					c.Next()
					return
				}
			}
		}

		// 2. Validate Header
		tokenString := c.GetHeader("x-auth-id")
		if tokenString == "" {
			common.Error(c, http.StatusUnauthorized, "MISSING_AUTH_HEADER", "x-auth-id header is required")
			c.Abort()
			return
		}

		// 3. Parse and Validate Token
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			common.Error(c, http.StatusUnauthorized, "INVALID_TOKEN", "Invalid or expired token")
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			common.Error(c, http.StatusUnauthorized, "INVALID_CLAIMS", "Could not parse token claims")
			c.Abort()
			return
		}

		userID, _ := claims["sub"].(string)
		userType, _ := claims["type"].(string)

		apiUser := APIUser{
			UserID:   userID,
			UserType: models.UserType(userType),
		}

		// Inject APIUser into Gin context
		c.Set("apiUser", apiUser)

		c.Next()
	}
}

// GetAPIUser retrieves the injected APIUser from the context
func GetAPIUser(c *gin.Context) (APIUser, bool) {
	val, exists := c.Get("apiUser")
	if !exists {
		return APIUser{}, false
	}
	user, ok := val.(APIUser)
	return user, ok
}

// RoleMiddleware restricts access to specific user types
func RoleMiddleware(allowedTypes ...models.UserType) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := GetAPIUser(c)
		if !exists {
			common.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
			c.Abort()
			return
		}

		isAllowed := false
		for _, t := range allowedTypes {
			if user.UserType == t {
				isAllowed = true
				break
			}
		}

		if !isAllowed {
			common.Error(c, http.StatusForbidden, "FORBIDDEN", "You do not have permission to access this resource")
			c.Abort()
			return
		}

		c.Next()
	}
}
