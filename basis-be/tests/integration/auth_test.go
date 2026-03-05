package integration

import (
	"basis-be/common"
	"basis-be/models"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

func (s *IntegrationTestSuite) TestAuthAndMerchantFlow() {
	// 1. Register a Basis Ops User (Public)
	basisOps := map[string]string{
		"email":      "basis@example.com",
		"password":   "password123",
		"first_name": "Basis",
		"last_name":  "User",
		"type":       "BASIS_OPS",
	}
	basisOpsJSON, _ := json.Marshal(basisOps)
	req, _ := http.NewRequest("POST", "/v1/auth/register", bytes.NewBuffer(basisOpsJSON))
	w := httptest.NewRecorder()
	s.App.Router.ServeHTTP(w, req)
	s.Equal(http.StatusOK, w.Code)

	// 2. Login as Basis Ops to get a token
	loginBasis := map[string]string{
		"email":    "basis@example.com",
		"password": "password123",
	}
	loginBasisJSON, _ := json.Marshal(loginBasis)
	req, _ = http.NewRequest("POST", "/v1/auth/login", bytes.NewBuffer(loginBasisJSON))
	w = httptest.NewRecorder()
	s.App.Router.ServeHTTP(w, req)
	s.Equal(http.StatusOK, w.Code)

	var loginBasisResp common.ResponseEnvelope
	json.Unmarshal(w.Body.Bytes(), &loginBasisResp)
	basisToken := loginBasisResp.Payload.(map[string]interface{})["token"].(string)

	// 3. Create a Merchant "Shrumps" (Protected - use Basis Ops Token)
	shrumps := models.Merchant{
		Name: "Shrumps",
		Slug: "shrumps",
	}
	shrumpsJSON, _ := json.Marshal(shrumps)
	req, _ = http.NewRequest("POST", "/v1/merchants", bytes.NewBuffer(shrumpsJSON))
	req.Header.Set("x-auth-id", basisToken)
	w = httptest.NewRecorder()
	s.App.Router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)
	var merchantResp common.ResponseEnvelope
	json.Unmarshal(w.Body.Bytes(), &merchantResp)
	
	merchantPayload, _ := json.Marshal(merchantResp.Payload)
	var createdMerchant models.Merchant
	json.Unmarshal(merchantPayload, &createdMerchant)

	s.Equal("Shrumps", createdMerchant.Name)
	s.True(strings.HasPrefix(createdMerchant.ID, "mer_"))

	// 4. Register a Merchant Admin User for Shrumps (Public)
	merchantAdmin := map[string]interface{}{
		"email":       "admin@shrumps.com",
		"password":    "password123",
		"first_name":  "Shrumps",
		"last_name":   "Admin",
		"type":        "MERCHANT_ADMIN",
		"merchant_id": createdMerchant.ID,
	}
	merchantAdminJSON, _ := json.Marshal(merchantAdmin)
	req, _ = http.NewRequest("POST", "/v1/auth/register", bytes.NewBuffer(merchantAdminJSON))
	w = httptest.NewRecorder()
	s.App.Router.ServeHTTP(w, req)
	s.Equal(http.StatusOK, w.Code)

	// 5. Login as Merchant Admin
	loginAdmin := map[string]string{
		"email":    "admin@shrumps.com",
		"password": "password123",
	}
	loginAdminJSON, _ := json.Marshal(loginAdmin)
	req, _ = http.NewRequest("POST", "/v1/auth/login", bytes.NewBuffer(loginAdminJSON))
	w = httptest.NewRecorder()
	s.App.Router.ServeHTTP(w, req)
	s.Equal(http.StatusOK, w.Code)
	
	var loginAdminResp common.ResponseEnvelope
	json.Unmarshal(w.Body.Bytes(), &loginAdminResp)
	adminToken := loginAdminResp.Payload.(map[string]interface{})["token"].(string)
	userMap := loginAdminResp.Payload.(map[string]interface{})["user"].(map[string]interface{})

	// 6. Verify JWT Claims for Admin
	token, _ := jwt.Parse(adminToken, func(t *jwt.Token) (interface{}, error) {
		return []byte("test_secret"), nil
	})
	claims := token.Claims.(jwt.MapClaims)
	s.Equal(userMap["id"], claims["sub"])
	s.Equal("MERCHANT_ADMIN", claims["type"])

	// 6. Test Protected Route with JWT (/v1/auth/me)
	req, _ = http.NewRequest("GET", "/v1/auth/me", nil)
	req.Header.Set("x-auth-id", adminToken)
	w = httptest.NewRecorder()
	s.App.Router.ServeHTTP(w, req)
	s.Equal(http.StatusOK, w.Code)

	// 7. Test Protected Route with JWT (merchants)
	req, _ = http.NewRequest("GET", "/v1/merchants/"+createdMerchant.ID, nil)
	req.Header.Set("x-auth-id", adminToken)
	w = httptest.NewRecorder()
	s.App.Router.ServeHTTP(w, req)
	s.Equal(http.StatusOK, w.Code)
	
	// 8. Test Protected Route WITHOUT header (Should Fail)
	req, _ = http.NewRequest("GET", "/v1/merchants/"+createdMerchant.ID, nil)
	w = httptest.NewRecorder()
	s.App.Router.ServeHTTP(w, req)
	s.Equal(http.StatusUnauthorized, w.Code)
}
