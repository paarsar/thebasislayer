package services

import (
	"basis-be/models"
	"basis-be/repository"
)

type CustomerService struct {
	customerRepo repository.CustomerRepository
}

type PaginatedCustomers struct {
	Customers []models.Customer `json:"customers"`
	Total     int64             `json:"total"`
	Page      int               `json:"page"`
	Limit     int               `json:"limit"`
}

func NewCustomerService(customerRepo repository.CustomerRepository) *CustomerService {
	return &CustomerService{customerRepo: customerRepo}
}

func (s *CustomerService) CreateCustomer(customer *models.Customer) error {
	return s.customerRepo.Create(customer)
}

func (s *CustomerService) GetCustomer(id string) (*models.Customer, error) {
	return s.customerRepo.GetByID(id)
}

func (s *CustomerService) ListCustomers(merchantID string, page, limit int, query string) (*PaginatedCustomers, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}

	customers, total, err := s.customerRepo.GetByMerchantID(merchantID, page, limit, query)
	if err != nil {
		return nil, err
	}

	return &PaginatedCustomers{
		Customers: customers,
		Total:     total,
		Page:      page,
		Limit:     limit,
	}, nil
}

func (s *CustomerService) UpdateCustomer(customer *models.Customer) error {
	return s.customerRepo.Update(customer)
}

func (s *CustomerService) DeleteCustomer(id string) error {
	return s.customerRepo.Delete(id)
}
