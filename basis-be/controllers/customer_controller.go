package controllers

import (
	"basis-be/common"
	"basis-be/models"
	"basis-be/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CustomerController struct {
	customerService *services.CustomerService
}

func NewCustomerController(customerService *services.CustomerService) *CustomerController {
	return &CustomerController{customerService: customerService}
}

func (ctrl *CustomerController) Create(c *gin.Context) {
	merchantID := c.Param("id")
	var customer models.Customer
	if err := c.ShouldBindJSON(&customer); err != nil {
		common.Error(c, http.StatusBadRequest, "INVALID_INPUT", err.Error())
		return
	}
	customer.MerchantID = merchantID

	if err := ctrl.customerService.CreateCustomer(&customer); err != nil {
		common.Error(c, http.StatusInternalServerError, "CUSTOMER_CREATION_FAILED", err.Error())
		return
	}

	common.Success(c, customer)
}

func (ctrl *CustomerController) Get(c *gin.Context) {
	id := c.Param("customer_id")
	customer, err := ctrl.customerService.GetCustomer(id)
	if err != nil {
		common.Error(c, http.StatusNotFound, "CUSTOMER_NOT_FOUND", "Customer not found")
		return
	}

	common.Success(c, customer)
}

func (ctrl *CustomerController) List(c *gin.Context) {
	merchantID := c.Param("id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	query := c.Query("q")

	paginated, err := ctrl.customerService.ListCustomers(merchantID, page, limit, query)
	if err != nil {
		common.Error(c, http.StatusInternalServerError, "CUSTOMER_FETCH_FAILED", err.Error())
		return
	}

	common.Success(c, paginated)
}

func (ctrl *CustomerController) Update(c *gin.Context) {
	id := c.Param("customer_id")
	var customer models.Customer
	if err := c.ShouldBindJSON(&customer); err != nil {
		common.Error(c, http.StatusBadRequest, "INVALID_INPUT", err.Error())
		return
	}
	customer.ID = id

	if err := ctrl.customerService.UpdateCustomer(&customer); err != nil {
		common.Error(c, http.StatusInternalServerError, "CUSTOMER_UPDATE_FAILED", err.Error())
		return
	}

	common.Success(c, customer)
}

func (ctrl *CustomerController) Delete(c *gin.Context) {
	id := c.Param("customer_id")
	if err := ctrl.customerService.DeleteCustomer(id); err != nil {
		common.Error(c, http.StatusInternalServerError, "CUSTOMER_DELETE_FAILED", err.Error())
		return
	}

	common.Success(c, gin.H{"message": "Customer deleted successfully"})
}
