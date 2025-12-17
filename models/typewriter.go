package models

// Typewriter represents a typewriter in the collection
type Typewriter struct {
	ID           string `json:"id"`
	Manufacturer string `json:"manufacturer"`
	Model        string `json:"model"`
	Year         int    `json:"year"`
	Condition    string `json:"condition"`
	Serial       string `json:"serial"`
}
