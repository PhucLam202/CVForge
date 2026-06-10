package cv

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// CV is the metadata record for one resume. Section content lives in separate
// tables so it can be edited independently.
type CV struct {
	ID            uuid.UUID `json:"id"`
	UserID        uuid.UUID `json:"-"`
	Title         string    `json:"title"`
	Slug          string    `json:"slug"`
	TargetRole    *string   `json:"targetRole,omitempty"`
	TargetLevel   *string   `json:"targetLevel,omitempty"`
	TargetCountry *string   `json:"targetCountry,omitempty"`
	Language      string    `json:"language"`
	TemplateCode  string    `json:"templateCode"`
	ThemeColor    string    `json:"themeColor"`
	CoverImageURL *string   `json:"coverImageUrl,omitempty"`
	IsPublic      bool      `json:"isPublic"`
	Version       int       `json:"version"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

// FullCV is the aggregate shape used by editor, public CV rendering, and AI
// snapshot creation.
type FullCV struct {
	CV           CV            `json:"cv"`
	Profile      *Profile      `json:"profile,omitempty"`
	EditorState  *EditorState  `json:"editorState,omitempty"`
	Experiences  []Experience  `json:"experiences"`
	Educations   []Education   `json:"educations"`
	Skills       []Skill       `json:"skills"`
	Projects     []Project     `json:"projects"`
	Certificates []Certificate `json:"certificates"`
}

// EditorState stores the visual layout state needed to restore the CV editor.
type EditorState struct {
	SectionOrder       json.RawMessage `json:"sectionOrder"`
	SectionDisplayByID json.RawMessage `json:"sectionDisplayById"`
	LayoutDensity      string          `json:"layoutDensity"`
	HeaderLayout       string          `json:"headerLayout"`
	PageLayout         string          `json:"pageLayout"`
	TextStyles         json.RawMessage `json:"textStyles"`
	FontFamily         *string         `json:"fontFamily,omitempty"`
	CreatedAt          time.Time       `json:"createdAt"`
	UpdatedAt          time.Time       `json:"updatedAt"`
}

// ExportPDFRequest selects private CVs owned by the current user for download.
// The response is a ZIP archive with one PDF file per CV.
type ExportPDFRequest struct {
	CVIDs []uuid.UUID `json:"cvIds" validate:"required,min=1,max=20,dive,required"`
}

// ExportFile is a binary download produced by the CV service.
type ExportFile struct {
	Filename    string
	ContentType string
	Data        []byte
}

// CreateRequest is the body for creating a new CV. Section data is added through
// separate endpoints after the CV exists.
type CreateRequest struct {
	Title         string  `json:"title" validate:"required,max=255"`
	TargetRole    *string `json:"targetRole" validate:"omitempty,max=255"`
	TargetLevel   *string `json:"targetLevel" validate:"omitempty,oneof=intern fresher junior middle senior"`
	TargetCountry *string `json:"targetCountry" validate:"omitempty,max=100"`
	Language      string  `json:"language" validate:"omitempty,oneof=en vi"`
	CoverImageURL *string `json:"coverImageUrl" validate:"omitempty,url"`
}

// UpdateMetaRequest changes high-level CV metadata without changing the slug.
type UpdateMetaRequest struct {
	Title         string  `json:"title" validate:"required,max=255"`
	TargetRole    *string `json:"targetRole" validate:"omitempty,max=255"`
	TargetLevel   *string `json:"targetLevel" validate:"omitempty,oneof=intern fresher junior middle senior"`
	TargetCountry *string `json:"targetCountry" validate:"omitempty,max=100"`
	Language      string  `json:"language" validate:"required,oneof=en vi"`
	CoverImageURL *string `json:"coverImageUrl" validate:"omitempty,url"`
	Version       int     `json:"version" validate:"required,min=1"`
}

// PublishRequest toggles whether a CV can be viewed through the public slug API.
type PublishRequest struct {
	IsPublic bool `json:"isPublic"`
	Version  int  `json:"version" validate:"required,min=1"`
}

// EditorStateRequest saves the editor layout and text styling state. Editor
// state is intentionally not version-locked with CV content edits.
type EditorStateRequest struct {
	SectionOrder       json.RawMessage `json:"sectionOrder" validate:"required"`
	SectionDisplayByID json.RawMessage `json:"sectionDisplayById" validate:"required"`
	LayoutDensity      string          `json:"layoutDensity" validate:"required,max=50"`
	HeaderLayout       string          `json:"headerLayout" validate:"required,max=50"`
	PageLayout         string          `json:"pageLayout" validate:"required,max=50"`
	TextStyles         json.RawMessage `json:"textStyles" validate:"required"`
	FontFamily         *string         `json:"fontFamily" validate:"omitempty,max=100"`
	Version            int             `json:"version"`
}

// SetTemplateRequest changes the selected template and protects against stale
// writes with the current CV version.
type SetTemplateRequest struct {
	TemplateCode string `json:"templateCode" validate:"required,max=100"`
	Version      int    `json:"version" validate:"required,min=1"`
}

// SetThemeRequest changes the selected theme and protects against stale writes
// with the current CV version.
type SetThemeRequest struct {
	ThemeColor string `json:"themeColor" validate:"required,max=50"`
	Version    int    `json:"version" validate:"required,min=1"`
}

// Profile is the one-to-one personal profile section for a CV.
type Profile struct {
	ID           uuid.UUID `json:"id"`
	CVID         uuid.UUID `json:"cvId"`
	FullName     *string   `json:"fullName,omitempty"`
	Headline     *string   `json:"headline,omitempty"`
	Email        *string   `json:"email,omitempty"`
	Phone        *string   `json:"phone,omitempty"`
	Location     *string   `json:"location,omitempty"`
	LinkedInURL  *string   `json:"linkedinUrl,omitempty"`
	GitHubURL    *string   `json:"githubUrl,omitempty"`
	PortfolioURL *string   `json:"portfolioUrl,omitempty"`
	Summary      *string   `json:"summary,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// ProfileRequest is used for upserting the profile section.
type ProfileRequest struct {
	FullName     *string `json:"fullName" validate:"omitempty,max=255"`
	Headline     *string `json:"headline" validate:"omitempty,max=255"`
	Email        *string `json:"email" validate:"omitempty,email"`
	Phone        *string `json:"phone" validate:"omitempty,max=100"`
	Location     *string `json:"location" validate:"omitempty,max=255"`
	LinkedInURL  *string `json:"linkedinUrl" validate:"omitempty,url"`
	GitHubURL    *string `json:"githubUrl" validate:"omitempty,url"`
	PortfolioURL *string `json:"portfolioUrl" validate:"omitempty,url"`
	Summary      *string `json:"summary"`
}

// Experience represents one work experience entry. Achievements and tech stack
// are JSON arrays so the frontend can control their exact list shape.
type Experience struct {
	ID           uuid.UUID       `json:"id"`
	CVID         uuid.UUID       `json:"cvId"`
	Company      string          `json:"company"`
	Position     string          `json:"position"`
	Location     *string         `json:"location,omitempty"`
	StartDate    *time.Time      `json:"startDate,omitempty"`
	EndDate      *time.Time      `json:"endDate,omitempty"`
	IsCurrent    bool            `json:"isCurrent"`
	Description  *string         `json:"description,omitempty"`
	Achievements json.RawMessage `json:"achievements"`
	TechStack    json.RawMessage `json:"techStack"`
	SortOrder    int             `json:"sortOrder"`
}

// ExperienceRequest is used for creating or updating a work experience entry.
type ExperienceRequest struct {
	Company      string          `json:"company" validate:"required,max=255"`
	Position     string          `json:"position" validate:"required,max=255"`
	Location     *string         `json:"location" validate:"omitempty,max=255"`
	StartDate    *time.Time      `json:"startDate"`
	EndDate      *time.Time      `json:"endDate"`
	IsCurrent    bool            `json:"isCurrent"`
	Description  *string         `json:"description"`
	Achievements json.RawMessage `json:"achievements"`
	TechStack    json.RawMessage `json:"techStack"`
	SortOrder    int             `json:"sortOrder"`
}

// Education represents one education entry in a CV.
type Education struct {
	ID           uuid.UUID  `json:"id"`
	CVID         uuid.UUID  `json:"cvId"`
	School       string     `json:"school"`
	Degree       *string    `json:"degree,omitempty"`
	FieldOfStudy *string    `json:"fieldOfStudy,omitempty"`
	StartDate    *time.Time `json:"startDate,omitempty"`
	EndDate      *time.Time `json:"endDate,omitempty"`
	Description  *string    `json:"description,omitempty"`
	SortOrder    int        `json:"sortOrder"`
}

// EducationRequest is used for creating or updating an education entry.
type EducationRequest struct {
	School       string     `json:"school" validate:"required,max=255"`
	Degree       *string    `json:"degree" validate:"omitempty,max=255"`
	FieldOfStudy *string    `json:"fieldOfStudy" validate:"omitempty,max=255"`
	StartDate    *time.Time `json:"startDate"`
	EndDate      *time.Time `json:"endDate"`
	Description  *string    `json:"description"`
	SortOrder    int        `json:"sortOrder"`
}

// Skill represents one skill entry. Category can group skills such as Backend,
// Frontend, Database, DevOps, or Cloud.
type Skill struct {
	ID        uuid.UUID `json:"id"`
	CVID      uuid.UUID `json:"cvId"`
	Name      string    `json:"name"`
	Category  *string   `json:"category,omitempty"`
	Level     *string   `json:"level,omitempty"`
	SortOrder int       `json:"sortOrder"`
}

// SkillRequest is used for creating or updating a skill entry.
type SkillRequest struct {
	Name      string  `json:"name" validate:"required,max=100"`
	Category  *string `json:"category" validate:"omitempty,max=100"`
	Level     *string `json:"level" validate:"omitempty,oneof=beginner intermediate advanced expert"`
	SortOrder int     `json:"sortOrder"`
}

// Project represents one project entry. TechStack and Highlights are JSON
// arrays to preserve ordered bullets from the frontend.
type Project struct {
	ID          uuid.UUID       `json:"id"`
	CVID        uuid.UUID       `json:"cvId"`
	Name        string          `json:"name"`
	Description *string         `json:"description,omitempty"`
	Role        *string         `json:"role,omitempty"`
	TechStack   json.RawMessage `json:"techStack"`
	ProjectURL  *string         `json:"projectUrl,omitempty"`
	GitHubURL   *string         `json:"githubUrl,omitempty"`
	Highlights  json.RawMessage `json:"highlights"`
	SortOrder   int             `json:"sortOrder"`
}

// ProjectRequest is used for creating or updating a project entry.
type ProjectRequest struct {
	Name        string          `json:"name" validate:"required,max=255"`
	Description *string         `json:"description"`
	Role        *string         `json:"role" validate:"omitempty,max=255"`
	TechStack   json.RawMessage `json:"techStack"`
	ProjectURL  *string         `json:"projectUrl" validate:"omitempty,url"`
	GitHubURL   *string         `json:"githubUrl" validate:"omitempty,url"`
	Highlights  json.RawMessage `json:"highlights"`
	SortOrder   int             `json:"sortOrder"`
}

// Certificate represents one certificate or credential entry.
type Certificate struct {
	ID            uuid.UUID  `json:"id"`
	CVID          uuid.UUID  `json:"cvId"`
	Name          string     `json:"name"`
	Issuer        *string    `json:"issuer,omitempty"`
	IssuedDate    *time.Time `json:"issuedDate,omitempty"`
	CredentialURL *string    `json:"credentialUrl,omitempty"`
	Description   *string    `json:"description,omitempty"`
	SortOrder     int        `json:"sortOrder"`
}

// CertificateRequest is used for creating or updating a certificate entry.
type CertificateRequest struct {
	Name          string     `json:"name" validate:"required,max=255"`
	Issuer        *string    `json:"issuer" validate:"omitempty,max=255"`
	IssuedDate    *time.Time `json:"issuedDate"`
	CredentialURL *string    `json:"credentialUrl" validate:"omitempty,url"`
	Description   *string    `json:"description"`
	SortOrder     int        `json:"sortOrder"`
}
