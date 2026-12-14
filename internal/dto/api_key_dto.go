package dto

import "time"

type GenerateAPIKeyRequest struct {
	Name string `json:"name" binding:"required,min=2,max=100"`
}

type GenerateAPIKeyResponse struct {
	ID              uint      `json:"id"`
	KeyID           string    `json:"key_id"`
	ApplicationID   string    `json:"application_id"`
	ApplicationName string    `json:"application_name"`
	Name            string    `json:"name"`
	Environment     string    `json:"environment"`
	Key             string    `json:"key"`
	MaskedKey       string    `json:"masked_key"`
	CreatedAt       time.Time `json:"created_at"`
}
