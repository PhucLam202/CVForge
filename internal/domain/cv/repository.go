package cv

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "github.com/cps/cvforge/internal/database/db"
	"github.com/cps/cvforge/internal/platform/pgconv"
	"github.com/cps/cvforge/internal/platform/tx"
)

type repo struct {
	queries *db.Queries
	pool    *pgxpool.Pool
	tx      tx.Manager
}

func NewRepository(queries *db.Queries, pool *pgxpool.Pool) *repo {
	return &repo{queries: queries, pool: pool, tx: tx.NewManager(pool)}
}

func (r *repo) OwnsCV(ctx context.Context, userID uuid.UUID, cvID uuid.UUID) (bool, error) {
	_, err := r.queries.GetCVForOwner(ctx, db.GetCVForOwnerParams{ID: cvID, UserID: userID})
	if err == pgx.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (r *repo) slugExists(ctx context.Context, value string) (bool, error) {
	return r.queries.SlugExists(ctx, value)
}

func (r *repo) create(ctx context.Context, userID uuid.UUID, input CreateRequest, slug string) (CV, error) {
	var out CV
	err := r.tx.Run(ctx, func(transaction pgx.Tx) error {
		q := r.queries.WithTx(transaction)
		row, err := q.CreateCV(ctx, db.CreateCVParams{
			UserID:        userID,
			Title:         input.Title,
			Slug:          slug,
			TargetRole:    pgconv.Text(input.TargetRole),
			TargetLevel:   pgconv.Text(input.TargetLevel),
			TargetCountry: pgconv.Text(input.TargetCountry),
			Language:      defaultString(input.Language, "en"),
			TemplateCode:  "modern-01",
			ThemeColor:    "blue",
			CoverImageUrl: pgconv.Text(input.CoverImageURL),
		})
		if err != nil {
			return err
		}
		if _, err := q.CreateEmptyProfile(ctx, row.ID); err != nil {
			return err
		}
		if _, err := q.CreateEmptyCVEditorState(ctx, row.ID); err != nil {
			return err
		}
		out = cvFromCreate(row)
		return nil
	})
	return out, err
}

func (r *repo) list(ctx context.Context, userID uuid.UUID, page int, limit int, search *string) ([]CV, int, error) {
	filter := ""
	if search != nil {
		filter = *search
	}
	count, err := r.queries.CountUserCVs(ctx, db.CountUserCVsParams{UserID: userID, Column2: filter})
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.queries.ListUserCVs(ctx, db.ListUserCVsParams{
		UserID:  userID,
		Column2: filter,
		Limit:   int32(limit),
		Offset:  int32((page - 1) * limit),
	})
	if err != nil {
		return nil, 0, err
	}
	items := make([]CV, 0, len(rows))
	for _, row := range rows {
		items = append(items, cvFromList(row))
	}
	return items, int(count), nil
}

func (r *repo) getForOwner(ctx context.Context, userID uuid.UUID, cvID uuid.UUID) (CV, error) {
	row, err := r.queries.GetCVForOwner(ctx, db.GetCVForOwnerParams{ID: cvID, UserID: userID})
	if err != nil {
		return CV{}, err
	}
	return cvFromOwner(row), nil
}

func (r *repo) getPublicBySlug(ctx context.Context, slug string) (CV, error) {
	row, err := r.queries.GetPublicCVBySlug(ctx, slug)
	if err != nil {
		return CV{}, err
	}
	return cvFromPublic(row), nil
}

func (r *repo) updateMeta(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input UpdateMetaRequest) (CV, error) {
	row, err := r.queries.UpdateCVMeta(ctx, db.UpdateCVMetaParams{
		ID:            cvID,
		UserID:        userID,
		Title:         input.Title,
		TargetRole:    pgconv.Text(input.TargetRole),
		TargetLevel:   pgconv.Text(input.TargetLevel),
		TargetCountry: pgconv.Text(input.TargetCountry),
		Language:      input.Language,
		CoverImageUrl: pgconv.Text(input.CoverImageURL),
		Version:       int32(input.Version),
	})
	if err != nil {
		return CV{}, err
	}
	return cvFromUpdate(row), nil
}

func (r *repo) delete(ctx context.Context, userID uuid.UUID, cvID uuid.UUID) error {
	return r.queries.SoftDeleteCV(ctx, db.SoftDeleteCVParams{ID: cvID, UserID: userID})
}

func (r *repo) setPublic(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input PublishRequest) (CV, error) {
	row, err := r.queries.SetCVPublicStatus(ctx, db.SetCVPublicStatusParams{ID: cvID, UserID: userID, IsPublic: input.IsPublic, Version: int32(input.Version)})
	if err != nil {
		return CV{}, err
	}
	return cvFromPublicStatus(row), nil
}

func (r *repo) setTemplate(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input SetTemplateRequest) (CV, error) {
	row, err := r.queries.SetCVTemplate(ctx, db.SetCVTemplateParams{ID: cvID, UserID: userID, TemplateCode: input.TemplateCode, Version: int32(input.Version)})
	if err != nil {
		return CV{}, err
	}
	return cvFromTemplate(row), nil
}

func (r *repo) setTheme(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input SetThemeRequest) (CV, error) {
	row, err := r.queries.SetCVTheme(ctx, db.SetCVThemeParams{ID: cvID, UserID: userID, ThemeColor: input.ThemeColor, Version: int32(input.Version)})
	if err != nil {
		return CV{}, err
	}
	return cvFromTheme(row), nil
}

func (r *repo) templateColors(ctx context.Context, code string) ([]string, bool, error) {
	tpl, err := r.queries.GetTemplateByCode(ctx, code)
	if err != nil {
		return nil, false, err
	}
	var colors []string
	if err := json.Unmarshal(tpl.SupportedColors, &colors); err != nil {
		return nil, false, err
	}
	return colors, tpl.IsActive, nil
}

func (r *repo) full(ctx context.Context, meta CV) (FullCV, error) {
	editorState, editorStateErr := r.queries.GetCVEditorState(ctx, meta.ID)
	if editorStateErr != nil && editorStateErr != pgx.ErrNoRows {
		return FullCV{}, editorStateErr
	}
	profile, err := r.queries.GetCVProfile(ctx, meta.ID)
	if err != nil && err != pgx.ErrNoRows {
		return FullCV{}, err
	}
	exps, err := r.queries.ListCVExperiences(ctx, meta.ID)
	if err != nil {
		return FullCV{}, err
	}
	edus, err := r.queries.ListCVEducations(ctx, meta.ID)
	if err != nil {
		return FullCV{}, err
	}
	skills, err := r.queries.ListCVSkills(ctx, meta.ID)
	if err != nil {
		return FullCV{}, err
	}
	projects, err := r.queries.ListCVProjects(ctx, meta.ID)
	if err != nil {
		return FullCV{}, err
	}
	certs, err := r.queries.ListCVCertificates(ctx, meta.ID)
	if err != nil {
		return FullCV{}, err
	}

	var p *Profile
	if err != pgx.ErrNoRows {
		mapped := profileFromDB(profile)
		p = &mapped
	}
	var es *EditorState
	if editorStateErr != pgx.ErrNoRows {
		mapped := editorStateFromDB(editorState)
		es = &mapped
	} else {
		mapped := defaultEditorState()
		es = &mapped
	}
	return FullCV{
		CV:           meta,
		Profile:      p,
		EditorState:  es,
		Experiences:  mapExperiences(exps),
		Educations:   mapEducations(edus),
		Skills:       mapSkills(skills),
		Projects:     mapProjects(projects),
		Certificates: mapCertificates(certs),
	}, nil
}

func (r *repo) upsertProfile(ctx context.Context, cvID uuid.UUID, input ProfileRequest) (Profile, error) {
	row, err := r.queries.UpsertCVProfile(ctx, db.UpsertCVProfileParams{
		CvID:         cvID,
		FullName:     pgconv.Text(input.FullName),
		Headline:     pgconv.Text(input.Headline),
		Email:        pgconv.Text(input.Email),
		Phone:        pgconv.Text(input.Phone),
		Location:     pgconv.Text(input.Location),
		LinkedinUrl:  pgconv.Text(input.LinkedInURL),
		GithubUrl:    pgconv.Text(input.GitHubURL),
		PortfolioUrl: pgconv.Text(input.PortfolioURL),
		Summary:      pgconv.Text(input.Summary),
	})
	if err != nil {
		return Profile{}, err
	}
	return profileFromDB(row), nil
}

func (r *repo) saveEditorState(ctx context.Context, cvID uuid.UUID, state EditorState) (EditorState, error) {
	row, err := r.queries.UpsertCVEditorState(ctx, editorStateParams(cvID, state))
	if err != nil {
		return EditorState{}, err
	}
	return editorStateFromDB(row), nil
}

func (r *repo) updateEditorState(ctx context.Context, _ uuid.UUID, cvID uuid.UUID, input EditorStateRequest) (EditorState, error) {
	row, err := r.queries.UpsertCVEditorState(ctx, editorStateParamsFromRequest(cvID, input))
	if err != nil {
		return EditorState{}, err
	}
	return editorStateFromDB(row), nil
}

func (r *repo) createExperience(ctx context.Context, cvID uuid.UUID, input ExperienceRequest) (Experience, error) {
	row, err := r.queries.CreateCVExperience(ctx, db.CreateCVExperienceParams{CvID: cvID, Company: input.Company, Position: input.Position, Location: pgconv.Text(input.Location), StartDate: pgconv.Date(input.StartDate), EndDate: pgconv.Date(input.EndDate), IsCurrent: input.IsCurrent, Description: pgconv.Text(input.Description), Achievements: jsonArray(input.Achievements), TechStack: jsonArray(input.TechStack), SortOrder: int32(input.SortOrder)})
	if err != nil {
		return Experience{}, err
	}
	return experienceFromDB(row), nil
}

func (r *repo) updateExperience(ctx context.Context, cvID uuid.UUID, id uuid.UUID, input ExperienceRequest) (Experience, error) {
	row, err := r.queries.UpdateCVExperience(ctx, db.UpdateCVExperienceParams{ID: id, CvID: cvID, Company: input.Company, Position: input.Position, Location: pgconv.Text(input.Location), StartDate: pgconv.Date(input.StartDate), EndDate: pgconv.Date(input.EndDate), IsCurrent: input.IsCurrent, Description: pgconv.Text(input.Description), Achievements: jsonArray(input.Achievements), TechStack: jsonArray(input.TechStack), SortOrder: int32(input.SortOrder)})
	if err != nil {
		return Experience{}, err
	}
	return experienceFromDB(row), nil
}

func (r *repo) deleteExperience(ctx context.Context, cvID uuid.UUID, id uuid.UUID) error {
	return r.queries.SoftDeleteCVExperience(ctx, db.SoftDeleteCVExperienceParams{ID: id, CvID: cvID})
}

func (r *repo) createEducation(ctx context.Context, cvID uuid.UUID, input EducationRequest) (Education, error) {
	row, err := r.queries.CreateCVEducation(ctx, db.CreateCVEducationParams{CvID: cvID, School: input.School, Degree: pgconv.Text(input.Degree), FieldOfStudy: pgconv.Text(input.FieldOfStudy), StartDate: pgconv.Date(input.StartDate), EndDate: pgconv.Date(input.EndDate), Description: pgconv.Text(input.Description), SortOrder: int32(input.SortOrder)})
	if err != nil {
		return Education{}, err
	}
	return educationFromDB(row), nil
}

func (r *repo) updateEducation(ctx context.Context, cvID uuid.UUID, id uuid.UUID, input EducationRequest) (Education, error) {
	row, err := r.queries.UpdateCVEducation(ctx, db.UpdateCVEducationParams{ID: id, CvID: cvID, School: input.School, Degree: pgconv.Text(input.Degree), FieldOfStudy: pgconv.Text(input.FieldOfStudy), StartDate: pgconv.Date(input.StartDate), EndDate: pgconv.Date(input.EndDate), Description: pgconv.Text(input.Description), SortOrder: int32(input.SortOrder)})
	if err != nil {
		return Education{}, err
	}
	return educationFromDB(row), nil
}

func (r *repo) deleteEducation(ctx context.Context, cvID uuid.UUID, id uuid.UUID) error {
	return r.queries.SoftDeleteCVEducation(ctx, db.SoftDeleteCVEducationParams{ID: id, CvID: cvID})
}

func (r *repo) createSkill(ctx context.Context, cvID uuid.UUID, input SkillRequest) (Skill, error) {
	row, err := r.queries.CreateCVSkill(ctx, db.CreateCVSkillParams{CvID: cvID, Name: input.Name, Category: pgconv.Text(input.Category), Level: pgconv.Text(input.Level), SortOrder: int32(input.SortOrder)})
	if err != nil {
		return Skill{}, err
	}
	return skillFromDB(row), nil
}

func (r *repo) updateSkill(ctx context.Context, cvID uuid.UUID, id uuid.UUID, input SkillRequest) (Skill, error) {
	row, err := r.queries.UpdateCVSkill(ctx, db.UpdateCVSkillParams{ID: id, CvID: cvID, Name: input.Name, Category: pgconv.Text(input.Category), Level: pgconv.Text(input.Level), SortOrder: int32(input.SortOrder)})
	if err != nil {
		return Skill{}, err
	}
	return skillFromDB(row), nil
}

func (r *repo) deleteSkill(ctx context.Context, cvID uuid.UUID, id uuid.UUID) error {
	return r.queries.SoftDeleteCVSkill(ctx, db.SoftDeleteCVSkillParams{ID: id, CvID: cvID})
}

func (r *repo) createProject(ctx context.Context, cvID uuid.UUID, input ProjectRequest) (Project, error) {
	row, err := r.queries.CreateCVProject(ctx, db.CreateCVProjectParams{CvID: cvID, Name: input.Name, Description: pgconv.Text(input.Description), Role: pgconv.Text(input.Role), TechStack: jsonArray(input.TechStack), ProjectUrl: pgconv.Text(input.ProjectURL), GithubUrl: pgconv.Text(input.GitHubURL), Highlights: jsonArray(input.Highlights), SortOrder: int32(input.SortOrder)})
	if err != nil {
		return Project{}, err
	}
	return projectFromDB(row), nil
}

func (r *repo) updateProject(ctx context.Context, cvID uuid.UUID, id uuid.UUID, input ProjectRequest) (Project, error) {
	row, err := r.queries.UpdateCVProject(ctx, db.UpdateCVProjectParams{ID: id, CvID: cvID, Name: input.Name, Description: pgconv.Text(input.Description), Role: pgconv.Text(input.Role), TechStack: jsonArray(input.TechStack), ProjectUrl: pgconv.Text(input.ProjectURL), GithubUrl: pgconv.Text(input.GitHubURL), Highlights: jsonArray(input.Highlights), SortOrder: int32(input.SortOrder)})
	if err != nil {
		return Project{}, err
	}
	return projectFromDB(row), nil
}

func (r *repo) deleteProject(ctx context.Context, cvID uuid.UUID, id uuid.UUID) error {
	return r.queries.SoftDeleteCVProject(ctx, db.SoftDeleteCVProjectParams{ID: id, CvID: cvID})
}

func (r *repo) createCertificate(ctx context.Context, cvID uuid.UUID, input CertificateRequest) (Certificate, error) {
	row, err := r.queries.CreateCVCertificate(ctx, db.CreateCVCertificateParams{CvID: cvID, Name: input.Name, Issuer: pgconv.Text(input.Issuer), IssuedDate: pgconv.Date(input.IssuedDate), CredentialUrl: pgconv.Text(input.CredentialURL), Description: pgconv.Text(input.Description), SortOrder: int32(input.SortOrder)})
	if err != nil {
		return Certificate{}, err
	}
	return certificateFromDB(row), nil
}

func (r *repo) updateCertificate(ctx context.Context, cvID uuid.UUID, id uuid.UUID, input CertificateRequest) (Certificate, error) {
	row, err := r.queries.UpdateCVCertificate(ctx, db.UpdateCVCertificateParams{ID: id, CvID: cvID, Name: input.Name, Issuer: pgconv.Text(input.Issuer), IssuedDate: pgconv.Date(input.IssuedDate), CredentialUrl: pgconv.Text(input.CredentialURL), Description: pgconv.Text(input.Description), SortOrder: int32(input.SortOrder)})
	if err != nil {
		return Certificate{}, err
	}
	return certificateFromDB(row), nil
}

func (r *repo) deleteCertificate(ctx context.Context, cvID uuid.UUID, id uuid.UUID) error {
	return r.queries.SoftDeleteCVCertificate(ctx, db.SoftDeleteCVCertificateParams{ID: id, CvID: cvID})
}

func jsonArray(value json.RawMessage) json.RawMessage {
	if len(value) == 0 {
		return json.RawMessage("[]")
	}
	return value
}

func defaultString(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func cvBase(id uuid.UUID, userID uuid.UUID, title string, slug string, targetRole pgtype.Text, targetLevel pgtype.Text, targetCountry pgtype.Text, language string, templateCode string, themeColor string, coverImageURL pgtype.Text, isPublic bool, version int32, createdAt pgtype.Timestamptz, updatedAt pgtype.Timestamptz) CV {
	return CV{ID: id, UserID: userID, Title: title, Slug: slug, TargetRole: pgconv.TextPtr(targetRole), TargetLevel: pgconv.TextPtr(targetLevel), TargetCountry: pgconv.TextPtr(targetCountry), Language: language, TemplateCode: templateCode, ThemeColor: themeColor, CoverImageURL: pgconv.TextPtr(coverImageURL), IsPublic: isPublic, Version: int(version), CreatedAt: createdAt.Time, UpdatedAt: updatedAt.Time}
}

func cvFromCreate(r db.CreateCVRow) CV {
	return cvBase(r.ID, r.UserID, r.Title, r.Slug, r.TargetRole, r.TargetLevel, r.TargetCountry, r.Language, r.TemplateCode, r.ThemeColor, r.CoverImageUrl, r.IsPublic, r.Version, r.CreatedAt, r.UpdatedAt)
}
func cvFromList(r db.ListUserCVsRow) CV {
	return cvBase(r.ID, r.UserID, r.Title, r.Slug, r.TargetRole, r.TargetLevel, r.TargetCountry, r.Language, r.TemplateCode, r.ThemeColor, r.CoverImageUrl, r.IsPublic, r.Version, r.CreatedAt, r.UpdatedAt)
}
func cvFromOwner(r db.GetCVForOwnerRow) CV {
	return cvBase(r.ID, r.UserID, r.Title, r.Slug, r.TargetRole, r.TargetLevel, r.TargetCountry, r.Language, r.TemplateCode, r.ThemeColor, r.CoverImageUrl, r.IsPublic, r.Version, r.CreatedAt, r.UpdatedAt)
}
func cvFromPublic(r db.GetPublicCVBySlugRow) CV {
	return cvBase(r.ID, r.UserID, r.Title, r.Slug, r.TargetRole, r.TargetLevel, r.TargetCountry, r.Language, r.TemplateCode, r.ThemeColor, r.CoverImageUrl, r.IsPublic, r.Version, r.CreatedAt, r.UpdatedAt)
}
func cvFromUpdate(r db.UpdateCVMetaRow) CV {
	return cvBase(r.ID, r.UserID, r.Title, r.Slug, r.TargetRole, r.TargetLevel, r.TargetCountry, r.Language, r.TemplateCode, r.ThemeColor, r.CoverImageUrl, r.IsPublic, r.Version, r.CreatedAt, r.UpdatedAt)
}
func cvFromPublicStatus(r db.SetCVPublicStatusRow) CV {
	return cvBase(r.ID, r.UserID, r.Title, r.Slug, r.TargetRole, r.TargetLevel, r.TargetCountry, r.Language, r.TemplateCode, r.ThemeColor, r.CoverImageUrl, r.IsPublic, r.Version, r.CreatedAt, r.UpdatedAt)
}
func cvFromTemplate(r db.SetCVTemplateRow) CV {
	return cvBase(r.ID, r.UserID, r.Title, r.Slug, r.TargetRole, r.TargetLevel, r.TargetCountry, r.Language, r.TemplateCode, r.ThemeColor, r.CoverImageUrl, r.IsPublic, r.Version, r.CreatedAt, r.UpdatedAt)
}
func cvFromTheme(r db.SetCVThemeRow) CV {
	return cvBase(r.ID, r.UserID, r.Title, r.Slug, r.TargetRole, r.TargetLevel, r.TargetCountry, r.Language, r.TemplateCode, r.ThemeColor, r.CoverImageUrl, r.IsPublic, r.Version, r.CreatedAt, r.UpdatedAt)
}

func profileFromDB(r db.CvProfile) Profile {
	return Profile{ID: r.ID, CVID: r.CvID, FullName: pgconv.TextPtr(r.FullName), Headline: pgconv.TextPtr(r.Headline), Email: pgconv.TextPtr(r.Email), Phone: pgconv.TextPtr(r.Phone), Location: pgconv.TextPtr(r.Location), LinkedInURL: pgconv.TextPtr(r.LinkedinUrl), GitHubURL: pgconv.TextPtr(r.GithubUrl), PortfolioURL: pgconv.TextPtr(r.PortfolioUrl), Summary: pgconv.TextPtr(r.Summary), CreatedAt: r.CreatedAt.Time, UpdatedAt: r.UpdatedAt.Time}
}
func experienceFromDB(r db.CvExperience) Experience {
	return Experience{ID: r.ID, CVID: r.CvID, Company: r.Company, Position: r.Position, Location: pgconv.TextPtr(r.Location), StartDate: datePtr(r.StartDate), EndDate: datePtr(r.EndDate), IsCurrent: r.IsCurrent, Description: pgconv.TextPtr(r.Description), Achievements: jsonArray(r.Achievements), TechStack: jsonArray(r.TechStack), SortOrder: int(r.SortOrder)}
}
func educationFromDB(r db.CvEducation) Education {
	return Education{ID: r.ID, CVID: r.CvID, School: r.School, Degree: pgconv.TextPtr(r.Degree), FieldOfStudy: pgconv.TextPtr(r.FieldOfStudy), StartDate: datePtr(r.StartDate), EndDate: datePtr(r.EndDate), Description: pgconv.TextPtr(r.Description), SortOrder: int(r.SortOrder)}
}
func skillFromDB(r db.CvSkill) Skill {
	return Skill{ID: r.ID, CVID: r.CvID, Name: r.Name, Category: pgconv.TextPtr(r.Category), Level: pgconv.TextPtr(r.Level), SortOrder: int(r.SortOrder)}
}
func projectFromDB(r db.CvProject) Project {
	return Project{ID: r.ID, CVID: r.CvID, Name: r.Name, Description: pgconv.TextPtr(r.Description), Role: pgconv.TextPtr(r.Role), TechStack: jsonArray(r.TechStack), ProjectURL: pgconv.TextPtr(r.ProjectUrl), GitHubURL: pgconv.TextPtr(r.GithubUrl), Highlights: jsonArray(r.Highlights), SortOrder: int(r.SortOrder)}
}
func certificateFromDB(r db.CvCertificate) Certificate {
	return Certificate{ID: r.ID, CVID: r.CvID, Name: r.Name, Issuer: pgconv.TextPtr(r.Issuer), IssuedDate: datePtr(r.IssuedDate), CredentialURL: pgconv.TextPtr(r.CredentialUrl), Description: pgconv.TextPtr(r.Description), SortOrder: int(r.SortOrder)}
}

func editorStateFromDB(r db.CvEditorState) EditorState {
	return EditorState{
		SectionOrder:       jsonArray(r.SectionOrder),
		SectionDisplayByID: jsonArray(r.SectionDisplayByID),
		LayoutDensity:      r.LayoutDensity,
		HeaderLayout:       r.HeaderLayout,
		PageLayout:         r.PageLayout,
		TextStyles:         jsonArray(r.TextStyles),
		FontFamily:         pgconv.TextPtr(r.FontFamily),
		CreatedAt:          r.CreatedAt.Time,
		UpdatedAt:          r.UpdatedAt.Time,
	}
}

func mapExperiences(rows []db.CvExperience) []Experience {
	items := make([]Experience, 0, len(rows))
	for _, row := range rows {
		items = append(items, experienceFromDB(row))
	}
	return items
}
func mapEducations(rows []db.CvEducation) []Education {
	items := make([]Education, 0, len(rows))
	for _, row := range rows {
		items = append(items, educationFromDB(row))
	}
	return items
}
func mapSkills(rows []db.CvSkill) []Skill {
	items := make([]Skill, 0, len(rows))
	for _, row := range rows {
		items = append(items, skillFromDB(row))
	}
	return items
}
func mapProjects(rows []db.CvProject) []Project {
	items := make([]Project, 0, len(rows))
	for _, row := range rows {
		items = append(items, projectFromDB(row))
	}
	return items
}
func mapCertificates(rows []db.CvCertificate) []Certificate {
	items := make([]Certificate, 0, len(rows))
	for _, row := range rows {
		items = append(items, certificateFromDB(row))
	}
	return items
}

func datePtr(value pgtype.Date) *time.Time { return pgconv.DatePtr(value) }

func editorStateParams(cvID uuid.UUID, state EditorState) db.UpsertCVEditorStateParams {
	return db.UpsertCVEditorStateParams{
		CvID:               cvID,
		SectionOrder:       jsonArray(state.SectionOrder),
		SectionDisplayByID: jsonArray(state.SectionDisplayByID),
		LayoutDensity:      state.LayoutDensity,
		HeaderLayout:       state.HeaderLayout,
		PageLayout:         state.PageLayout,
		TextStyles:         jsonArray(state.TextStyles),
		FontFamily:         pgconv.Text(state.FontFamily),
	}
}

func editorStateParamsFromRequest(cvID uuid.UUID, input EditorStateRequest) db.UpsertCVEditorStateParams {
	return db.UpsertCVEditorStateParams{
		CvID:               cvID,
		SectionOrder:       jsonArray(input.SectionOrder),
		SectionDisplayByID: jsonArray(input.SectionDisplayByID),
		LayoutDensity:      input.LayoutDensity,
		HeaderLayout:       input.HeaderLayout,
		PageLayout:         input.PageLayout,
		TextStyles:         jsonArray(input.TextStyles),
		FontFamily:         pgconv.Text(input.FontFamily),
	}
}
