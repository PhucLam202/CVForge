package cv

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/cps/cvforge/internal/domain/apperr"
	slugpkg "github.com/cps/cvforge/pkg/slug"
)

type service struct {
	repo *repo
}

func NewService(repo *repo) Service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, userID uuid.UUID, input CreateRequest) (CV, error) {
	slug, err := s.uniqueSlug(ctx, input.Title)
	if err != nil {
		return CV{}, apperr.Internal(err)
	}
	out, err := s.repo.create(ctx, userID, input, slug)
	return out, wrapDB(err, "CV not found")
}

func (s *service) List(ctx context.Context, userID uuid.UUID, page int, limit int, search *string) ([]CV, int, error) {
	items, total, err := s.repo.list(ctx, userID, page, limit, search)
	if err != nil {
		return nil, 0, apperr.Internal(err)
	}
	return items, total, nil
}

func (s *service) GetFull(ctx context.Context, userID uuid.UUID, cvID uuid.UUID) (FullCV, error) {
	meta, err := s.repo.getForOwner(ctx, userID, cvID)
	if err != nil {
		return FullCV{}, wrapDB(err, "CV not found")
	}
	return s.repo.full(ctx, meta)
}

func (s *service) GetPublic(ctx context.Context, slug string) (FullCV, error) {
	meta, err := s.repo.getPublicBySlug(ctx, slug)
	if err != nil {
		return FullCV{}, wrapDB(err, "Public CV not found")
	}
	full, err := s.repo.full(ctx, meta)
	if err != nil {
		return FullCV{}, apperr.Internal(err)
	}
	return full, nil
}

func (s *service) UpdateMeta(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input UpdateMetaRequest) (CV, error) {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return CV{}, err
	}
	out, err := s.repo.updateMeta(ctx, userID, cvID, input)
	return out, wrapStaleWrite(err, "CV not found")
}

func (s *service) Delete(ctx context.Context, userID uuid.UUID, cvID uuid.UUID) error {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return err
	}
	return wrapDB(s.repo.delete(ctx, userID, cvID), "CV not found")
}

func (s *service) Duplicate(ctx context.Context, userID uuid.UUID, cvID uuid.UUID) (CV, error) {
	source, err := s.GetFull(ctx, userID, cvID)
	if err != nil {
		return CV{}, err
	}
	title := source.CV.Title + " Copy"
	input := CreateRequest{Title: title, TargetRole: source.CV.TargetRole, TargetLevel: source.CV.TargetLevel, TargetCountry: source.CV.TargetCountry, Language: source.CV.Language}
	copyCV, err := s.Create(ctx, userID, input)
	if err != nil {
		return CV{}, err
	}
	if source.Profile != nil {
		if _, err := s.repo.upsertProfile(ctx, copyCV.ID, ProfileRequest{FullName: source.Profile.FullName, Headline: source.Profile.Headline, Email: source.Profile.Email, Phone: source.Profile.Phone, Location: source.Profile.Location, LinkedInURL: source.Profile.LinkedInURL, GitHubURL: source.Profile.GitHubURL, PortfolioURL: source.Profile.PortfolioURL, Summary: source.Profile.Summary}); err != nil {
			return CV{}, apperr.Internal(err)
		}
	}
	for _, item := range source.Experiences {
		if _, err := s.repo.createExperience(ctx, copyCV.ID, ExperienceRequest{Company: item.Company, Position: item.Position, Location: item.Location, StartDate: item.StartDate, EndDate: item.EndDate, IsCurrent: item.IsCurrent, Description: item.Description, Achievements: item.Achievements, TechStack: item.TechStack, SortOrder: item.SortOrder}); err != nil {
			return CV{}, apperr.Internal(err)
		}
	}
	for _, item := range source.Educations {
		if _, err := s.repo.createEducation(ctx, copyCV.ID, EducationRequest{School: item.School, Degree: item.Degree, FieldOfStudy: item.FieldOfStudy, StartDate: item.StartDate, EndDate: item.EndDate, Description: item.Description, SortOrder: item.SortOrder}); err != nil {
			return CV{}, apperr.Internal(err)
		}
	}
	for _, item := range source.Skills {
		if _, err := s.repo.createSkill(ctx, copyCV.ID, SkillRequest{Name: item.Name, Category: item.Category, Level: item.Level, SortOrder: item.SortOrder}); err != nil {
			return CV{}, apperr.Internal(err)
		}
	}
	for _, item := range source.Projects {
		if _, err := s.repo.createProject(ctx, copyCV.ID, ProjectRequest{Name: item.Name, Description: item.Description, Role: item.Role, TechStack: item.TechStack, ProjectURL: item.ProjectURL, GitHubURL: item.GitHubURL, Highlights: item.Highlights, SortOrder: item.SortOrder}); err != nil {
			return CV{}, apperr.Internal(err)
		}
	}
	for _, item := range source.Certificates {
		if _, err := s.repo.createCertificate(ctx, copyCV.ID, CertificateRequest{Name: item.Name, Issuer: item.Issuer, IssuedDate: item.IssuedDate, CredentialURL: item.CredentialURL, Description: item.Description, SortOrder: item.SortOrder}); err != nil {
			return CV{}, apperr.Internal(err)
		}
	}
	if source.EditorState != nil {
		if _, err := s.repo.saveEditorState(ctx, copyCV.ID, *source.EditorState); err != nil {
			return CV{}, apperr.Internal(err)
		}
	} else {
		if _, err := s.repo.saveEditorState(ctx, copyCV.ID, defaultEditorState()); err != nil {
			return CV{}, apperr.Internal(err)
		}
	}
	return copyCV, nil
}

func (s *service) Publish(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input PublishRequest) (CV, error) {
	if input.IsPublic {
		full, err := s.GetFull(ctx, userID, cvID)
		if err != nil {
			return CV{}, err
		}
		if full.Profile == nil || full.Profile.FullName == nil || *full.Profile.FullName == "" {
			return CV{}, apperr.New(400, "VALIDATION_ERROR", "Profile fullName is required before publishing")
		}
		p := full.Profile
		if isEmpty(p.Email) && isEmpty(p.LinkedInURL) && isEmpty(p.GitHubURL) && isEmpty(p.PortfolioURL) {
			return CV{}, apperr.New(400, "VALIDATION_ERROR", "At least one contact method is required before publishing")
		}
	}
	out, err := s.repo.setPublic(ctx, userID, cvID, input)
	return out, wrapStaleWrite(err, "CV not found")
}

func (s *service) UpdateEditorState(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input EditorStateRequest) (EditorState, error) {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return EditorState{}, err
	}
	if err := validateEditorState(input); err != nil {
		return EditorState{}, err
	}
	out, err := s.repo.updateEditorState(ctx, userID, cvID, input)
	return out, wrapStaleWrite(err, "CV not found")
}

func (s *service) SetTemplate(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input SetTemplateRequest) (CV, error) {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return CV{}, err
	}
	_, active, err := s.repo.templateColors(ctx, input.TemplateCode)
	if err != nil {
		return CV{}, wrapDB(err, "Template not found")
	}
	if !active {
		return CV{}, apperr.NotFound("Template not found")
	}
	out, err := s.repo.setTemplate(ctx, userID, cvID, input)
	return out, wrapStaleWrite(err, "CV not found")
}

func (s *service) SetTheme(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input SetThemeRequest) (CV, error) {
	meta, err := s.repo.getForOwner(ctx, userID, cvID)
	if err != nil {
		return CV{}, wrapDB(err, "CV not found")
	}
	colors, active, err := s.repo.templateColors(ctx, meta.TemplateCode)
	if err != nil {
		return CV{}, wrapDB(err, "Template not found")
	}
	if !active || !contains(colors, input.ThemeColor) {
		return CV{}, apperr.New(400, "VALIDATION_ERROR", "Theme color is not supported by selected template")
	}
	out, err := s.repo.setTheme(ctx, userID, cvID, input)
	return out, wrapStaleWrite(err, "CV not found")
}

func (s *service) UpsertProfile(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input ProfileRequest) (Profile, error) {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return Profile{}, err
	}
	out, err := s.repo.upsertProfile(ctx, cvID, input)
	return out, wrapDB(err, "CV not found")
}
func (s *service) CreateExperience(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input ExperienceRequest) (Experience, error) {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return Experience{}, err
	}
	if err := validateExperience(input); err != nil {
		return Experience{}, err
	}
	out, err := s.repo.createExperience(ctx, cvID, input)
	return out, wrapDB(err, "Experience not found")
}
func (s *service) UpdateExperience(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, id uuid.UUID, input ExperienceRequest) (Experience, error) {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return Experience{}, err
	}
	if err := validateExperience(input); err != nil {
		return Experience{}, err
	}
	out, err := s.repo.updateExperience(ctx, cvID, id, input)
	return out, wrapDB(err, "Experience not found")
}
func (s *service) DeleteExperience(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, id uuid.UUID) error {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return err
	}
	return wrapDB(s.repo.deleteExperience(ctx, cvID, id), "Experience not found")
}
func (s *service) CreateEducation(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input EducationRequest) (Education, error) {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return Education{}, err
	}
	out, err := s.repo.createEducation(ctx, cvID, input)
	return out, wrapDB(err, "Education not found")
}
func (s *service) UpdateEducation(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, id uuid.UUID, input EducationRequest) (Education, error) {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return Education{}, err
	}
	out, err := s.repo.updateEducation(ctx, cvID, id, input)
	return out, wrapDB(err, "Education not found")
}
func (s *service) DeleteEducation(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, id uuid.UUID) error {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return err
	}
	return wrapDB(s.repo.deleteEducation(ctx, cvID, id), "Education not found")
}
func (s *service) CreateSkill(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input SkillRequest) (Skill, error) {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return Skill{}, err
	}
	out, err := s.repo.createSkill(ctx, cvID, input)
	return out, wrapDB(err, "Skill not found")
}
func (s *service) UpdateSkill(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, id uuid.UUID, input SkillRequest) (Skill, error) {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return Skill{}, err
	}
	out, err := s.repo.updateSkill(ctx, cvID, id, input)
	return out, wrapDB(err, "Skill not found")
}
func (s *service) DeleteSkill(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, id uuid.UUID) error {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return err
	}
	return wrapDB(s.repo.deleteSkill(ctx, cvID, id), "Skill not found")
}
func (s *service) CreateProject(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input ProjectRequest) (Project, error) {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return Project{}, err
	}
	if err := validateArrays(input.TechStack, input.Highlights); err != nil {
		return Project{}, err
	}
	out, err := s.repo.createProject(ctx, cvID, input)
	return out, wrapDB(err, "Project not found")
}
func (s *service) UpdateProject(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, id uuid.UUID, input ProjectRequest) (Project, error) {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return Project{}, err
	}
	if err := validateArrays(input.TechStack, input.Highlights); err != nil {
		return Project{}, err
	}
	out, err := s.repo.updateProject(ctx, cvID, id, input)
	return out, wrapDB(err, "Project not found")
}
func (s *service) DeleteProject(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, id uuid.UUID) error {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return err
	}
	return wrapDB(s.repo.deleteProject(ctx, cvID, id), "Project not found")
}
func (s *service) CreateCertificate(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input CertificateRequest) (Certificate, error) {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return Certificate{}, err
	}
	out, err := s.repo.createCertificate(ctx, cvID, input)
	return out, wrapDB(err, "Certificate not found")
}
func (s *service) UpdateCertificate(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, id uuid.UUID, input CertificateRequest) (Certificate, error) {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return Certificate{}, err
	}
	out, err := s.repo.updateCertificate(ctx, cvID, id, input)
	return out, wrapDB(err, "Certificate not found")
}
func (s *service) DeleteCertificate(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, id uuid.UUID) error {
	if err := s.requireOwner(ctx, userID, cvID); err != nil {
		return err
	}
	return wrapDB(s.repo.deleteCertificate(ctx, cvID, id), "Certificate not found")
}

func (s *service) requireOwner(ctx context.Context, userID uuid.UUID, cvID uuid.UUID) error {
	ok, err := s.repo.OwnsCV(ctx, userID, cvID)
	if err != nil {
		return apperr.Internal(err)
	}
	if !ok {
		return apperr.NotFound("CV not found")
	}
	return nil
}

func (s *service) uniqueSlug(ctx context.Context, title string) (string, error) {
	base := slugpkg.FromTitle(title)
	for i := 0; i < 100; i++ {
		candidate := slugpkg.WithSuffix(base, i)
		exists, err := s.repo.slugExists(ctx, candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}
	return "", errors.New("unable to generate unique slug")
}

func validateExperience(input ExperienceRequest) error {
	if input.IsCurrent && input.EndDate != nil {
		return apperr.New(400, "VALIDATION_ERROR", "endDate must be null when isCurrent is true")
	}
	return validateArrays(input.Achievements, input.TechStack)
}

func validateEditorState(input EditorStateRequest) error {
	if err := validateJSONValue(input.SectionOrder, "sectionOrder", true); err != nil {
		return err
	}
	if err := validateJSONValue(input.SectionDisplayByID, "sectionDisplayById", false); err != nil {
		return err
	}
	if err := validateJSONValue(input.TextStyles, "textStyles", false); err != nil {
		return err
	}
	if input.LayoutDensity == "" || input.HeaderLayout == "" || input.PageLayout == "" {
		return apperr.New(400, "VALIDATION_ERROR", "layoutDensity, headerLayout, and pageLayout are required")
	}
	return nil
}

func validateJSONValue(raw json.RawMessage, field string, array bool) error {
	if len(raw) == 0 {
		return apperr.New(400, "VALIDATION_ERROR", field+" is required")
	}
	if array {
		var value []any
		if err := json.Unmarshal(raw, &value); err != nil {
			return apperr.New(400, "VALIDATION_ERROR", field+" must be a JSON array")
		}
		return nil
	}
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil {
		return apperr.New(400, "VALIDATION_ERROR", field+" must be a JSON object")
	}
	return nil
}

func defaultEditorState() EditorState {
	return EditorState{
		SectionOrder:       json.RawMessage("[]"),
		SectionDisplayByID: json.RawMessage("{}"),
		LayoutDensity:      "comfortable",
		HeaderLayout:       "stacked",
		PageLayout:         "a4",
		TextStyles:         json.RawMessage("{}"),
	}
}

func validateArrays(values ...json.RawMessage) error {
	for _, raw := range values {
		if len(raw) == 0 {
			continue
		}
		var arr []interface{}
		if err := json.Unmarshal(raw, &arr); err != nil {
			return apperr.New(400, "VALIDATION_ERROR", "JSON fields must be arrays")
		}
	}
	return nil
}

func wrapDB(err error, notFoundMessage string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return apperr.NotFound(notFoundMessage)
	}
	return apperr.Internal(err)
}

func wrapStaleWrite(err error, notFoundMessage string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return apperr.Conflict("CV was updated by another request. Reload the latest version and try again")
	}
	return wrapDB(err, notFoundMessage)
}

func isEmpty(value *string) bool { return value == nil || *value == "" }

func contains(values []string, needle string) bool {
	for _, value := range values {
		if value == needle {
			return true
		}
	}
	return false
}
