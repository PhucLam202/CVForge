package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/cps/cvforge/internal/audit"
	"github.com/cps/cvforge/internal/config"
	"github.com/cps/cvforge/internal/domain/aireview"
	"github.com/cps/cvforge/internal/domain/auth"
	"github.com/cps/cvforge/internal/domain/cv"
	"github.com/cps/cvforge/internal/domain/template"
	"github.com/cps/cvforge/internal/response"
	"github.com/cps/cvforge/internal/server"
	"github.com/cps/cvforge/internal/validation"
	appjwt "github.com/cps/cvforge/pkg/jwt"
)

const (
	testAccessSecret  = "unit-test-access-secret"
	testRefreshSecret = "unit-test-refresh-secret"
)

var (
	testUserID = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	testCVID   = uuid.MustParse("22222222-2222-2222-2222-222222222222")
	testItemID = uuid.MustParse("33333333-3333-3333-3333-333333333333")
)

func TestGlobalRoutesSetSecurityHeaders(t *testing.T) {
	router := newTestRouter(t)

	res := perform(router, http.MethodGet, "/api/v1/health", "", "")

	if res.Code != http.StatusOK {
		t.Fatalf("expected health to be public, got status %d body %s", res.Code, res.Body.String())
	}
	assertHeader(t, res, "X-Content-Type-Options", "nosniff")
	assertHeader(t, res, "X-Frame-Options", "DENY")
	assertHeader(t, res, "Referrer-Policy", "no-referrer")
	assertHeader(t, res, "Content-Type", "application/json")
}

func TestPrivateAPIRoutesRequireAccessToken(t *testing.T) {
	router := newTestRouter(t)
	routes := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/auth/me"},
		{http.MethodPost, "/api/v1/cvs/"},
		{http.MethodGet, "/api/v1/cvs/"},
		{http.MethodPost, "/api/v1/cvs/export-pdf"},
		{http.MethodGet, "/api/v1/cvs/" + testCVID.String()},
		{http.MethodPut, "/api/v1/cvs/" + testCVID.String()},
		{http.MethodDelete, "/api/v1/cvs/" + testCVID.String()},
		{http.MethodPost, "/api/v1/cvs/" + testCVID.String() + "/duplicate"},
		{http.MethodPut, "/api/v1/cvs/" + testCVID.String() + "/publish"},
		{http.MethodPut, "/api/v1/cvs/" + testCVID.String() + "/template"},
		{http.MethodPut, "/api/v1/cvs/" + testCVID.String() + "/theme"},
		{http.MethodPut, "/api/v1/cvs/" + testCVID.String() + "/editor-state"},
		{http.MethodPut, "/api/v1/cvs/" + testCVID.String() + "/profile"},
		{http.MethodPost, "/api/v1/cvs/" + testCVID.String() + "/experiences"},
		{http.MethodPut, "/api/v1/cvs/" + testCVID.String() + "/experiences/" + testItemID.String()},
		{http.MethodDelete, "/api/v1/cvs/" + testCVID.String() + "/experiences/" + testItemID.String()},
		{http.MethodPost, "/api/v1/cvs/" + testCVID.String() + "/educations"},
		{http.MethodPut, "/api/v1/cvs/" + testCVID.String() + "/educations/" + testItemID.String()},
		{http.MethodDelete, "/api/v1/cvs/" + testCVID.String() + "/educations/" + testItemID.String()},
		{http.MethodPost, "/api/v1/cvs/" + testCVID.String() + "/skills"},
		{http.MethodPut, "/api/v1/cvs/" + testCVID.String() + "/skills/" + testItemID.String()},
		{http.MethodDelete, "/api/v1/cvs/" + testCVID.String() + "/skills/" + testItemID.String()},
		{http.MethodPost, "/api/v1/cvs/" + testCVID.String() + "/projects"},
		{http.MethodPut, "/api/v1/cvs/" + testCVID.String() + "/projects/" + testItemID.String()},
		{http.MethodDelete, "/api/v1/cvs/" + testCVID.String() + "/projects/" + testItemID.String()},
		{http.MethodPost, "/api/v1/cvs/" + testCVID.String() + "/certificates"},
		{http.MethodPut, "/api/v1/cvs/" + testCVID.String() + "/certificates/" + testItemID.String()},
		{http.MethodDelete, "/api/v1/cvs/" + testCVID.String() + "/certificates/" + testItemID.String()},
		{http.MethodPost, "/api/v1/cvs/" + testCVID.String() + "/ai-review"},
		{http.MethodGet, "/api/v1/cvs/" + testCVID.String() + "/ai-reviews"},
		{http.MethodGet, "/api/v1/ai-reviews/" + testItemID.String()},
	}

	for _, route := range routes {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			res := perform(router, route.method, route.path, `{}`, "")
			assertEnvelopeCode(t, res, http.StatusUnauthorized, response.CodeUnauthorized)
		})
	}
}

func TestPrivateAPIRoutesRejectRefreshMalformedAndWronglySignedTokens(t *testing.T) {
	router := newTestRouter(t)
	refreshToken := mustToken(t, appjwt.RefreshToken, testRefreshSecret, time.Hour)
	wrongSecretToken := mustToken(t, appjwt.AccessToken, "wrong-secret", time.Hour)

	cases := []struct {
		name  string
		token string
	}{
		{"refresh token", refreshToken},
		{"wrong signing secret", wrongSecretToken},
		{"malformed token", "not-a-jwt"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := perform(router, http.MethodGet, "/api/v1/auth/me", "", "Bearer "+tc.token)
			assertEnvelopeCode(t, res, http.StatusUnauthorized, response.CodeUnauthorized)
		})
	}
}

func TestAuthenticatedRoutesReceiveUserIDFromAccessToken(t *testing.T) {
	authSvc := &mockAuthService{}
	router := newTestRouterWithServices(t, authSvc, &mockCVService{}, &mockTemplateService{}, &mockAIReviewService{})
	accessToken := mustToken(t, appjwt.AccessToken, testAccessSecret, time.Hour)

	res := perform(router, http.MethodGet, "/api/v1/auth/me", "", "Bearer "+accessToken)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d body %s", res.Code, res.Body.String())
	}
	if authSvc.meUserID != testUserID {
		t.Fatalf("expected service to receive user id %s, got %s", testUserID, authSvc.meUserID)
	}
}

func TestPublicAPIRoutesDoNotRequireToken(t *testing.T) {
	router := newTestRouter(t)

	cases := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/health"},
		{http.MethodGet, "/api/v1/templates/"},
		{http.MethodGet, "/api/v1/public/cvs/public-slug"},
	}

	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			res := perform(router, tc.method, tc.path, "", "")
			if res.Code != http.StatusOK {
				t.Fatalf("expected public route status 200, got %d body %s", res.Code, res.Body.String())
			}
		})
	}
}

func TestValidationRejectsUnknownFieldsAndInvalidPayloadsBeforeService(t *testing.T) {
	cvSvc := &mockCVService{}
	router := newTestRouterWithServices(t, &mockAuthService{}, cvSvc, &mockTemplateService{}, &mockAIReviewService{})
	accessToken := mustToken(t, appjwt.AccessToken, testAccessSecret, time.Hour)

	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{
			name:   "auth register rejects weak password",
			method: http.MethodPost,
			path:   "/api/v1/auth/register",
			body:   `{"email":"dev@example.com","password":"short","fullName":"Dev"}`,
		},
		{
			name:   "auth login rejects unknown field",
			method: http.MethodPost,
			path:   "/api/v1/auth/login",
			body:   `{"email":"dev@example.com","password":"password123","admin":true}`,
		},
		{
			name:   "auth login rejects trailing JSON",
			method: http.MethodPost,
			path:   "/api/v1/auth/login",
			body:   `{"email":"dev@example.com","password":"password123"}{"role":"admin"}`,
		},
		{
			name:   "cv create rejects unsupported enum",
			method: http.MethodPost,
			path:   "/api/v1/cvs/",
			body:   `{"title":"Backend CV","targetLevel":"root","language":"en"}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			authHeader := ""
			if tc.path == "/api/v1/cvs/" {
				authHeader = "Bearer " + accessToken
			}
			res := perform(router, tc.method, tc.path, tc.body, authHeader)
			assertEnvelopeCode(t, res, http.StatusBadRequest, response.CodeValidationError)
		})
	}

	if cvSvc.createCalled {
		t.Fatal("expected invalid CV payload to be rejected before reaching service")
	}
}

func TestInvalidUUIDPathParamsAreRejectedBeforeService(t *testing.T) {
	cvSvc := &mockCVService{}
	router := newTestRouterWithServices(t, &mockAuthService{}, cvSvc, &mockTemplateService{}, &mockAIReviewService{})
	accessToken := mustToken(t, appjwt.AccessToken, testAccessSecret, time.Hour)

	res := perform(router, http.MethodGet, "/api/v1/cvs/not-a-uuid", "", "Bearer "+accessToken)

	assertEnvelopeCode(t, res, http.StatusBadRequest, response.CodeValidationError)
	if cvSvc.getFullCalled {
		t.Fatal("expected invalid UUID to be rejected before reaching service")
	}
}

func TestExportPDFReturnsZipDownload(t *testing.T) {
	cvSvc := &mockCVService{}
	router := newTestRouterWithServices(t, &mockAuthService{}, cvSvc, &mockTemplateService{}, &mockAIReviewService{})
	accessToken := mustToken(t, appjwt.AccessToken, testAccessSecret, time.Hour)
	body := `{"cvIds":["` + testCVID.String() + `"]}`

	res := perform(router, http.MethodPost, "/api/v1/cvs/export-pdf", body, "Bearer "+accessToken)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d body %s", res.Code, res.Body.String())
	}
	assertHeader(t, res, "Content-Type", "application/zip")
	assertHeader(t, res, "Content-Disposition", `attachment; filename="cvs-export.zip"`)
	if !cvSvc.exportPDFsCalled {
		t.Fatal("expected export PDF service to be called")
	}
	if res.Body.Len() == 0 {
		t.Fatal("expected zip response body")
	}
}

func TestExportPDFRejectsInvalidPayloadBeforeService(t *testing.T) {
	cvSvc := &mockCVService{}
	router := newTestRouterWithServices(t, &mockAuthService{}, cvSvc, &mockTemplateService{}, &mockAIReviewService{})
	accessToken := mustToken(t, appjwt.AccessToken, testAccessSecret, time.Hour)

	res := perform(router, http.MethodPost, "/api/v1/cvs/export-pdf", `{"cvIds":[]}`, "Bearer "+accessToken)

	assertEnvelopeCode(t, res, http.StatusBadRequest, response.CodeValidationError)
	if cvSvc.exportPDFsCalled {
		t.Fatal("expected invalid export payload to be rejected before reaching service")
	}
}

func TestAllowedOriginPreflightUsesConfiguredCORS(t *testing.T) {
	router := newTestRouter(t)
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
	req.Header.Set("Origin", "https://app.example.com")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusOK && res.Code != http.StatusNoContent {
		t.Fatalf("expected CORS preflight success, got %d body %s", res.Code, res.Body.String())
	}
	assertHeader(t, res, "Access-Control-Allow-Origin", "https://app.example.com")
}

func TestAuditMiddlewareAddsTraceID(t *testing.T) {
	auditWriter := &mockAuditWriter{}
	router := newTestRouterWithAudit(t, auditWriter)

	body := `{"email":"dev@example.com","password":"password123"}`
	res := perform(router, http.MethodPost, "/api/v1/auth/login", body, "")

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d body %s", res.Code, res.Body.String())
	}

	var env response.Envelope
	if err := json.Unmarshal(res.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode response envelope: %v", err)
	}
	if env.TraceID == "" {
		t.Fatal("expected traceId in response body")
	}
	assertHeader(t, res, "X-Trace-Id", env.TraceID)

	if auditWriter.last.ID == uuid.Nil {
		t.Fatal("expected audit log writer to receive log id")
	}
	if auditWriter.last.TraceID != env.TraceID {
		t.Fatalf("expected log trace id %q, got %q", env.TraceID, auditWriter.last.TraceID)
	}
	if auditWriter.last.RequestBody == "" || auditWriter.last.ResponseBody == "" {
		t.Fatal("expected audit log to persist redacted bodies")
	}
	if bytes.Contains([]byte(auditWriter.last.RequestBody), []byte("password123")) {
		t.Fatalf("request body was not redacted: %s", auditWriter.last.RequestBody)
	}
	if bytes.Contains([]byte(auditWriter.last.ResponseBody), []byte(`"accessToken":"access"`)) || bytes.Contains([]byte(auditWriter.last.ResponseBody), []byte(`"refreshToken":"refresh"`)) {
		t.Fatalf("response body was not redacted: %s", auditWriter.last.ResponseBody)
	}
}

func TestLoginRateLimitReturnsTooManyRequests(t *testing.T) {
	router := newTestRouter(t)
	body := `{"email":"dev@example.com","password":"password123"}`

	for i := 0; i < 5; i++ {
		res := perform(router, http.MethodPost, "/api/v1/auth/login", body, "")
		if res.Code != http.StatusOK {
			t.Fatalf("request %d expected status 200 before limit, got %d body %s", i+1, res.Code, res.Body.String())
		}
	}

	res := perform(router, http.MethodPost, "/api/v1/auth/login", body, "")
	assertEnvelopeCode(t, res, http.StatusTooManyRequests, response.CodeRateLimited)
}

func newTestRouter(t *testing.T) chi.Router {
	t.Helper()
	return newTestRouterWithServices(t, &mockAuthService{}, &mockCVService{}, &mockTemplateService{}, &mockAIReviewService{})
}

func newTestRouterWithServices(t *testing.T, authSvc auth.Service, cvSvc cv.Service, templateSvc template.Service, aiSvc aireview.Service) chi.Router {
	return newTestRouterWithAuditAndServices(t, nil, authSvc, cvSvc, templateSvc, aiSvc)
}

func newTestRouterWithAudit(t *testing.T, auditWriter audit.Writer) chi.Router {
	t.Helper()
	return newTestRouterWithAuditAndServices(t, auditWriter, &mockAuthService{}, &mockCVService{}, &mockTemplateService{}, &mockAIReviewService{})
}

func newTestRouterWithAuditAndServices(t *testing.T, auditWriter audit.Writer, authSvc auth.Service, cvSvc cv.Service, templateSvc template.Service, aiSvc aireview.Service) chi.Router {
	t.Helper()
	cfg := config.Config{
		App: config.AppConfig{Version: "test"},
		CORS: config.CORSConfig{
			AllowedOrigins: []string{"https://app.example.com"},
		},
	}
	v := validation.New()
	r := server.NewRouter(cfg, auditWriter, nil)
	r.Mount("/api/v1/auth", auth.NewHandler(authSvc, v).Routes(testAccessSecret))
	r.Mount("/api/v1/cvs", cv.NewHandler(cvSvc, v).PrivateRoutes(testAccessSecret))
	r.Mount("/api/v1/public", cv.NewHandler(cvSvc, v).PublicRoutes())
	r.Mount("/api/v1/templates", template.NewHandler(templateSvc).Routes())
	aireview.NewHandler(aiSvc, v).RegisterRoutes(r, testAccessSecret)
	return r
}

func perform(router http.Handler, method string, path string, body string, authHeader string) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	if body == "" {
		reader = bytes.NewReader(nil)
	} else {
		reader = bytes.NewReader([]byte(body))
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

func mustToken(t *testing.T, tokenType appjwt.TokenType, secret string, ttl time.Duration) string {
	t.Helper()
	token, err := appjwt.Sign(testUserID, tokenType, secret, ttl)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return token
}

func assertEnvelopeCode(t *testing.T, res *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if res.Code != status {
		t.Fatalf("expected status %d, got %d body %s", status, res.Code, res.Body.String())
	}
	var envelope response.Envelope
	if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response envelope: %v", err)
	}
	if envelope.Success {
		t.Fatalf("expected failure envelope, got body %s", res.Body.String())
	}
	if envelope.Code != code {
		t.Fatalf("expected error code %q, got %q body %s", code, envelope.Code, res.Body.String())
	}
}

func assertHeader(t *testing.T, res *httptest.ResponseRecorder, key string, want string) {
	t.Helper()
	if got := res.Header().Get(key); got != want {
		t.Fatalf("expected header %s=%q, got %q", key, want, got)
	}
}

type mockAuthService struct {
	meUserID uuid.UUID
}

func (m *mockAuthService) Register(ctx context.Context, input auth.RegisterRequest) (auth.AuthResponse, error) {
	return auth.AuthResponse{User: auth.AuthUser{ID: testUserID, Email: input.Email}}, nil
}

func (m *mockAuthService) Login(ctx context.Context, input auth.LoginRequest) (auth.AuthResponse, error) {
	return auth.AuthResponse{User: auth.AuthUser{ID: testUserID, Email: input.Email}}, nil
}

func (m *mockAuthService) Refresh(ctx context.Context, input auth.RefreshRequest) (auth.TokenPair, error) {
	return auth.TokenPair{AccessToken: "access", RefreshToken: "refresh"}, nil
}

func (m *mockAuthService) Me(ctx context.Context, userID uuid.UUID) (auth.AuthUser, error) {
	m.meUserID = userID
	return auth.AuthUser{ID: userID, Email: "dev@example.com"}, nil
}

type mockTemplateService struct{}

func (m *mockTemplateService) List(ctx context.Context) ([]template.Template, error) {
	return []template.Template{{ID: uuid.New(), Code: "classic", Name: "Classic", SupportedColors: []string{"blue"}, IsActive: true}}, nil
}

type mockAIReviewService struct{}

func (m *mockAIReviewService) Create(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input aireview.CreateRequest) (aireview.Review, error) {
	return aireview.Review{ID: uuid.New(), CVID: cvID, UserID: userID, Status: aireview.StatusCompleted}, nil
}

func (m *mockAIReviewService) ListForCV(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, page int, limit int) ([]aireview.Review, error) {
	return []aireview.Review{{ID: uuid.New(), CVID: cvID, UserID: userID, Status: aireview.StatusCompleted}}, nil
}

func (m *mockAIReviewService) Get(ctx context.Context, userID uuid.UUID, reviewID uuid.UUID) (aireview.Review, error) {
	return aireview.Review{ID: reviewID, CVID: testCVID, UserID: userID, Status: aireview.StatusCompleted}, nil
}

type mockCVService struct {
	createCalled     bool
	getFullCalled    bool
	exportPDFsCalled bool
}

func (m *mockCVService) Create(ctx context.Context, userID uuid.UUID, input cv.CreateRequest) (cv.CV, error) {
	m.createCalled = true
	return cv.CV{ID: testCVID, UserID: userID, Title: input.Title, Slug: "backend-cv", Language: "en", TemplateCode: "classic", ThemeColor: "blue"}, nil
}

func (m *mockCVService) List(ctx context.Context, userID uuid.UUID, page int, limit int, search *string) ([]cv.CV, int, error) {
	return []cv.CV{{ID: testCVID, UserID: userID, Title: "Backend CV", Slug: "backend-cv", Language: "en"}}, 1, nil
}

func (m *mockCVService) GetFull(ctx context.Context, userID uuid.UUID, cvID uuid.UUID) (cv.FullCV, error) {
	m.getFullCalled = true
	return cv.FullCV{CV: cv.CV{ID: cvID, UserID: userID, Title: "Backend CV", Slug: "backend-cv", Language: "en"}}, nil
}

func (m *mockCVService) ExportPDFs(ctx context.Context, userID uuid.UUID, input cv.ExportPDFRequest) (cv.ExportFile, error) {
	m.exportPDFsCalled = true
	return cv.ExportFile{Filename: "cvs-export.zip", ContentType: "application/zip", Data: []byte("zip-data")}, nil
}

func (m *mockCVService) GetPublic(ctx context.Context, slug string) (cv.FullCV, error) {
	return cv.FullCV{CV: cv.CV{ID: testCVID, Title: "Public CV", Slug: slug, Language: "en", IsPublic: true}}, nil
}

func (m *mockCVService) UpdateMeta(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input cv.UpdateMetaRequest) (cv.CV, error) {
	return cv.CV{ID: cvID, UserID: userID, Title: input.Title, Slug: "backend-cv", Language: input.Language}, nil
}

func (m *mockCVService) Delete(ctx context.Context, userID uuid.UUID, cvID uuid.UUID) error {
	return nil
}

func (m *mockCVService) Duplicate(ctx context.Context, userID uuid.UUID, cvID uuid.UUID) (cv.CV, error) {
	return cv.CV{ID: uuid.New(), UserID: userID, Title: "Backend CV copy", Slug: "backend-cv-copy", Language: "en"}, nil
}

func (m *mockCVService) Publish(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input cv.PublishRequest) (cv.CV, error) {
	return cv.CV{ID: cvID, UserID: userID, Title: "Backend CV", Slug: "backend-cv", Language: "en", IsPublic: input.IsPublic}, nil
}

func (m *mockCVService) UpdateEditorState(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input cv.EditorStateRequest) (cv.EditorState, error) {
	return cv.EditorState{LayoutDensity: input.LayoutDensity, HeaderLayout: input.HeaderLayout, PageLayout: input.PageLayout, SectionOrder: input.SectionOrder, SectionDisplayByID: input.SectionDisplayByID, TextStyles: input.TextStyles, FontFamily: input.FontFamily}, nil
}

func (m *mockCVService) SetTemplate(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input cv.SetTemplateRequest) (cv.CV, error) {
	return cv.CV{ID: cvID, UserID: userID, Title: "Backend CV", Slug: "backend-cv", Language: "en", TemplateCode: input.TemplateCode, Version: input.Version + 1}, nil
}

func (m *mockCVService) SetTheme(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input cv.SetThemeRequest) (cv.CV, error) {
	return cv.CV{ID: cvID, UserID: userID, Title: "Backend CV", Slug: "backend-cv", Language: "en", ThemeColor: input.ThemeColor, Version: input.Version + 1}, nil
}

func (m *mockCVService) UpsertProfile(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input cv.ProfileRequest) (cv.Profile, error) {
	return cv.Profile{ID: uuid.New(), CVID: cvID}, nil
}

func (m *mockCVService) CreateExperience(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input cv.ExperienceRequest) (cv.Experience, error) {
	return cv.Experience{ID: uuid.New(), CVID: cvID, Company: input.Company, Position: input.Position}, nil
}

func (m *mockCVService) UpdateExperience(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, experienceID uuid.UUID, input cv.ExperienceRequest) (cv.Experience, error) {
	return cv.Experience{ID: experienceID, CVID: cvID, Company: input.Company, Position: input.Position}, nil
}

func (m *mockCVService) DeleteExperience(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, experienceID uuid.UUID) error {
	return nil
}

func (m *mockCVService) CreateEducation(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input cv.EducationRequest) (cv.Education, error) {
	return cv.Education{ID: uuid.New(), CVID: cvID, School: input.School}, nil
}

func (m *mockCVService) UpdateEducation(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, educationID uuid.UUID, input cv.EducationRequest) (cv.Education, error) {
	return cv.Education{ID: educationID, CVID: cvID, School: input.School}, nil
}

func (m *mockCVService) DeleteEducation(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, educationID uuid.UUID) error {
	return nil
}

func (m *mockCVService) CreateSkill(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input cv.SkillRequest) (cv.Skill, error) {
	return cv.Skill{ID: uuid.New(), CVID: cvID, Name: input.Name}, nil
}

func (m *mockCVService) UpdateSkill(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, skillID uuid.UUID, input cv.SkillRequest) (cv.Skill, error) {
	return cv.Skill{ID: skillID, CVID: cvID, Name: input.Name}, nil
}

func (m *mockCVService) DeleteSkill(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, skillID uuid.UUID) error {
	return nil
}

func (m *mockCVService) CreateProject(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input cv.ProjectRequest) (cv.Project, error) {
	return cv.Project{ID: uuid.New(), CVID: cvID, Name: input.Name}, nil
}

func (m *mockCVService) UpdateProject(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, projectID uuid.UUID, input cv.ProjectRequest) (cv.Project, error) {
	return cv.Project{ID: projectID, CVID: cvID, Name: input.Name}, nil
}

func (m *mockCVService) DeleteProject(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, projectID uuid.UUID) error {
	return nil
}

func (m *mockCVService) CreateCertificate(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input cv.CertificateRequest) (cv.Certificate, error) {
	return cv.Certificate{ID: uuid.New(), CVID: cvID, Name: input.Name}, nil
}

func (m *mockCVService) UpdateCertificate(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, certificateID uuid.UUID, input cv.CertificateRequest) (cv.Certificate, error) {
	return cv.Certificate{ID: certificateID, CVID: cvID, Name: input.Name}, nil
}

func (m *mockCVService) DeleteCertificate(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, certificateID uuid.UUID) error {
	return nil
}

type mockAuditWriter struct {
	last audit.RequestLog
}

func (m *mockAuditWriter) WriteRequestLog(ctx context.Context, log audit.RequestLog) (uuid.UUID, error) {
	m.last = log
	return log.ID, nil
}
