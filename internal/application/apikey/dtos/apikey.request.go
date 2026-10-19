package dtos

type CreateRequest struct {
	Label  string   `json:"label"`
	Scopes []string `json:"scopes"`
}
