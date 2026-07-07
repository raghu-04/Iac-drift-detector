package model

type ResourceModel struct {
	Type       string            `json:"type"`
	Name       string            `json:"name"`
	ID         string            `json:"id"`
	Provider   string            `json:"provider"`
	Region     string            `json:"region"`
	Attributes map[string]string `json:"attributes"`
	Tags       map[string]string `json:"tags"`
}
