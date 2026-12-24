package model

// Article holds normalized AP article metadata.
type Article struct {
	ID         int64  `json:"id"`
	URL        string `json:"url"`
	Title      string `json:"title"`
	ImageURL   string `json:"image_url,omitempty"`
	Blurb      string `json:"blurb,omitempty"`
	PostedAt   int64  `json:"posted_at"`
	UpdatedAt  int64  `json:"updated_at"`
	IngestedAt int64  `json:"ingested_at"`
	IsHidden   bool   `json:"is_hidden"`
}
