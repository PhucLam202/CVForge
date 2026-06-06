package template

import (
	"time"

	"github.com/google/uuid"
)

// Template describes one CV layout option that users can choose.
type Template struct {
	ID              uuid.UUID `json:"id"`
	Code            string    `json:"code"`
	Name            string    `json:"name"`
	Description     *string   `json:"description,omitempty"`
	PreviewImageURL *string   `json:"previewImageUrl,omitempty"`
	SupportedColors []string  `json:"supportedColors"`
	IsActive        bool      `json:"isActive"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

// SetTemplateRequest changes the selected template for a CV.
type SetTemplateRequest struct {
	TemplateCode string `json:"templateCode" validate:"required,max=100"`
	Version      int    `json:"version" validate:"required,min=1"`
}

// SetThemeRequest changes the selected theme color for a CV. The service should
// verify that the chosen color is supported by the selected template.
type SetThemeRequest struct {
	ThemeColor string `json:"themeColor" validate:"required,max=50"`
	Version    int    `json:"version" validate:"required,min=1"`
}
