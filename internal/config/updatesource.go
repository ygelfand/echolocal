package config

// UpdateSource is what the custom update channel follows: owner/name, or a manifest's address.
type UpdateSource struct {
	Source string `json:"source"`
}
