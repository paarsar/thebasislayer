package services

import (
	"basis-be/models"
	"basis-be/repository"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"
)

type APIKeyService struct {
	apiKeyRepo repository.APIKeyRepository
}

func NewAPIKeyService(apiKeyRepo repository.APIKeyRepository) *APIKeyService {
	return &APIKeyService{apiKeyRepo: apiKeyRepo}
}

// GenerateKey creates a new API key pair: a public key (id) and a private secret.
// It stores the hash of the secret for verification.
func (s *APIKeyService) CreateKey(merchantID, name, description string) (string, string, error) {
	// Generate a secure random secret
	secretBytes := make([]byte, 32)
	if _, err := rand.Read(secretBytes); err != nil {
		return "", "", err
	}
	secret := hex.EncodeToString(secretBytes)

	// Hash the secret for storage
	hash := sha256.Sum256([]byte(secret))
	secretHash := hex.EncodeToString(hash[:])

	apiKey := &models.APIKey{
		MerchantID:  merchantID,
		Name:        name,
		SecretHash:  secretHash,
		Description: description,
	}

	if err := s.apiKeyRepo.Create(apiKey); err != nil {
		return "", "", err
	}

	// Return the ID and the raw secret (only time the secret is visible)
	return apiKey.ID, secret, nil
}

func (s *APIKeyService) ListKeys(merchantID string) ([]models.APIKey, error) {
	return s.apiKeyRepo.GetByMerchantID(merchantID)
}

func (s *APIKeyService) RevokeKey(id string) error {
	return s.apiKeyRepo.Delete(id)
}

func (s *APIKeyService) VerifyKey(id, secret string) (bool, error) {
	apiKey, err := s.apiKeyRepo.GetByID(id)
	if err != nil {
		return false, err
	}

	if apiKey.RevokedAt != nil {
		return false, nil
	}

	hash := sha256.Sum256([]byte(secret))
	secretHash := hex.EncodeToString(hash[:])

	if apiKey.SecretHash != secretHash {
		return false, nil
	}

	// Update last used
	now := time.Now().Unix()
	apiKey.LastUsedAt = now
	// In a real implementation, we might want to update this asynchronously to avoid performance hits
	// _ = s.apiKeyRepo.Update(apiKey) 

	return true, nil
}
