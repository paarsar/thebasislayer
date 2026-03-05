package integration

import (
	"basis-be/common"
	"basis-be/models"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
)

func (s *IntegrationTestSuite) TestCustomerManagement() {
	// Create a Merchant "Shrumps" first, as we need an authenticated user.
	// We'll borrow the login logic from the auth_test to get a token.
	basisOps := map[string]string{
		"email":      "cust-test-basis@example.com",
		"password":   "password123",
		"type":       "BASIS_OPS",
	}
	basisOpsJSON, _ := json.Marshal(basisOps)
	req, _ := http.NewRequest("POST", "/v1/auth/register", bytes.NewBuffer(basisOpsJSON))
	w := httptest.NewRecorder()
	s.App.Router.ServeHTTP(w, req)
	s.Equal(http.StatusOK, w.Code)

	loginReq, _ := http.NewRequest("POST", "/v1/auth/login", bytes.NewBuffer(basisOpsJSON))
	w = httptest.NewRecorder()
	s.App.Router.ServeHTTP(w, loginReq)
	var loginResp common.ResponseEnvelope
	json.Unmarshal(w.Body.Bytes(), &loginResp)
	basisToken := loginResp.Payload.(map[string]interface{})["token"].(string)

	shrumps := models.Merchant{Name: "Shrumps Customers", Slug: "shrumps-customers"}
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

	// Test 1: Add a new customer to "Shrumps"
	newCustomer := models.Customer{
		ExternalID: "CRM-12345",
		FirstName:  "John",
		LastName:   "Doe",
		Email:      "john.doe@example.com",
	}
	customerJSON, _ := json.Marshal(newCustomer)
	addURL := fmt.Sprintf("/v1/merchants/%s/customers", createdMerchant.ID)
	req, _ = http.NewRequest("POST", addURL, bytes.NewBuffer(customerJSON))
	req.Header.Set("x-auth-id", basisToken)
	w = httptest.NewRecorder()
	s.App.Router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)
	var customerResp common.ResponseEnvelope
	json.Unmarshal(w.Body.Bytes(), &customerResp)
	customerPayload, _ := json.Marshal(customerResp.Payload)
	var createdCustomer models.Customer
	json.Unmarshal(customerPayload, &createdCustomer)

	s.Equal("CRM-12345", createdCustomer.ExternalID)
	s.Equal(createdMerchant.ID, createdCustomer.MerchantID)

	// Test 2: List customers for "Shrumps"
	listURL := fmt.Sprintf("/v1/merchants/%s/customers", createdMerchant.ID)
	req, _ = http.NewRequest("GET", listURL, nil)
	req.Header.Set("x-auth-id", basisToken)
	w = httptest.NewRecorder()
	s.App.Router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)
	var listResp common.ResponseEnvelope
	json.Unmarshal(w.Body.Bytes(), &listResp)
	
	paginatedData := listResp.Payload.(map[string]interface{})
	s.Equal(float64(1), paginatedData["total"])
	customers := paginatedData["customers"].([]interface{})
	s.Len(customers, 1)

	// Test 3: Remove the customer
	deleteURL := fmt.Sprintf("/v1/merchants/%s/customers/%s", createdMerchant.ID, createdCustomer.ID)
	req, _ = http.NewRequest("DELETE", deleteURL, nil)
	req.Header.Set("x-auth-id", basisToken)
	w = httptest.NewRecorder()
	s.App.Router.ServeHTTP(w, req)
	s.Equal(http.StatusOK, w.Code)

	// Verify the customer is gone
	req, _ = http.NewRequest("GET", listURL, nil)
	req.Header.Set("x-auth-id", basisToken)
	w = httptest.NewRecorder()
	s.App.Router.ServeHTTP(w, req)
	var listResp2 common.ResponseEnvelope
	json.Unmarshal(w.Body.Bytes(), &listResp2)
	paginatedData2 := listResp2.Payload.(map[string]interface{})
	s.Equal(float64(0), paginatedData2["total"])
}
