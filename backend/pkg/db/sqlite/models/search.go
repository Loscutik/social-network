package models

type SearchResult struct {
	EntityType string `json:"entityType"` // group or user
	ID         string `json:"id"`
	Name       string `json:"name"`
}
