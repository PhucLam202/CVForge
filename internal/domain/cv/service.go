package cv

import (
	"context"

	"github.com/google/uuid"
)

// Service defines the CV business operations. Handlers should call this
// interface instead of talking to sqlc/database code directly.
type Service interface {
	Create(ctx context.Context, userID uuid.UUID, input CreateRequest) (CV, error)
	List(ctx context.Context, userID uuid.UUID, page int, limit int, search *string) ([]CV, int, error)
	GetFull(ctx context.Context, userID uuid.UUID, cvID uuid.UUID) (FullCV, error)
	ExportPDFs(ctx context.Context, userID uuid.UUID, input ExportPDFRequest) (ExportFile, error)
	GetPublic(ctx context.Context, slug string) (FullCV, error)
	UpdateMeta(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input UpdateMetaRequest) (CV, error)
	Delete(ctx context.Context, userID uuid.UUID, cvID uuid.UUID) error
	Duplicate(ctx context.Context, userID uuid.UUID, cvID uuid.UUID) (CV, error)
	Publish(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input PublishRequest) (CV, error)
	UpdateEditorState(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input EditorStateRequest) (EditorState, error)
	SetTemplate(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input SetTemplateRequest) (CV, error)
	SetTheme(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input SetThemeRequest) (CV, error)
	UpsertProfile(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input ProfileRequest) (Profile, error)
	CreateExperience(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input ExperienceRequest) (Experience, error)
	UpdateExperience(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, experienceID uuid.UUID, input ExperienceRequest) (Experience, error)
	DeleteExperience(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, experienceID uuid.UUID) error
	CreateEducation(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input EducationRequest) (Education, error)
	UpdateEducation(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, educationID uuid.UUID, input EducationRequest) (Education, error)
	DeleteEducation(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, educationID uuid.UUID) error
	CreateSkill(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input SkillRequest) (Skill, error)
	UpdateSkill(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, skillID uuid.UUID, input SkillRequest) (Skill, error)
	DeleteSkill(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, skillID uuid.UUID) error
	CreateProject(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input ProjectRequest) (Project, error)
	UpdateProject(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, projectID uuid.UUID, input ProjectRequest) (Project, error)
	DeleteProject(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, projectID uuid.UUID) error
	CreateCertificate(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input CertificateRequest) (Certificate, error)
	UpdateCertificate(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, certificateID uuid.UUID, input CertificateRequest) (Certificate, error)
	DeleteCertificate(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, certificateID uuid.UUID) error
}

// Repository defines data access helpers that CV business logic depends on.
// More repository methods will be added as the implementation grows.
type Repository interface {
	OwnsCV(ctx context.Context, userID uuid.UUID, cvID uuid.UUID) (bool, error)
}
