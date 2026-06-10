package cv

import (
	"math"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/cps/cvforge/internal/domain/apperr"
	appmw "github.com/cps/cvforge/internal/middleware"
	"github.com/cps/cvforge/internal/platform/httpx"
	"github.com/cps/cvforge/internal/response"
	"github.com/cps/cvforge/internal/validation"
)

type Handler struct {
	service   Service
	validator *validation.Validator
}

func NewHandler(service Service, validator *validation.Validator) Handler {
	return Handler{service: service, validator: validator}
}

func (h Handler) PrivateRoutes(accessSecret string) chi.Router {
	r := chi.NewRouter()
	r.Use(appmw.Auth(accessSecret))
	r.Post("/", h.create)
	r.Get("/", h.list)
	r.Post("/export-pdf", h.exportPDFs)
	r.Get("/{id}", h.get)
	r.Put("/{id}", h.update)
	r.Delete("/{id}", h.delete)
	r.Post("/{id}/duplicate", h.duplicate)
	r.Put("/{id}/publish", h.publish)
	r.Put("/{id}/template", h.setTemplate)
	r.Put("/{id}/theme", h.setTheme)
	r.Put("/{id}/editor-state", h.updateEditorState)
	r.Put("/{id}/profile", h.upsertProfile)
	r.Post("/{id}/experiences", h.createExperience)
	r.Put("/{id}/experiences/{itemID}", h.updateExperience)
	r.Delete("/{id}/experiences/{itemID}", h.deleteExperience)
	r.Post("/{id}/educations", h.createEducation)
	r.Put("/{id}/educations/{itemID}", h.updateEducation)
	r.Delete("/{id}/educations/{itemID}", h.deleteEducation)
	r.Post("/{id}/skills", h.createSkill)
	r.Put("/{id}/skills/{itemID}", h.updateSkill)
	r.Delete("/{id}/skills/{itemID}", h.deleteSkill)
	r.Post("/{id}/projects", h.createProject)
	r.Put("/{id}/projects/{itemID}", h.updateProject)
	r.Delete("/{id}/projects/{itemID}", h.deleteProject)
	r.Post("/{id}/certificates", h.createCertificate)
	r.Put("/{id}/certificates/{itemID}", h.updateCertificate)
	r.Delete("/{id}/certificates/{itemID}", h.deleteCertificate)
	return r
}

func (h Handler) PublicRoutes() chi.Router {
	r := chi.NewRouter()
	r.Get("/cvs/{slug}", h.publicCV)
	return r
}

func (h Handler) create(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input CreateRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.Create(r.Context(), userID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.Created(w, "CV created successfully", out)
}

func (h Handler) list(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	page, limit := httpx.Pagination(r)
	items, total, err := h.service.List(r.Context(), userID, page, limit, httpx.OptionalQuery(r, "search"))
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "", response.Page{Items: items, Meta: response.PageMeta{Page: page, Limit: limit, Total: total, TotalPages: int(math.Ceil(float64(total) / float64(limit)))}})
}

func (h Handler) get(w http.ResponseWriter, r *http.Request) {
	userID, cvID, ok := h.userAndCV(w, r)
	if !ok {
		return
	}
	out, err := h.service.GetFull(r.Context(), userID, cvID)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "", out)
}

func (h Handler) exportPDFs(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input ExportPDFRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.ExportPDFs(r.Context(), userID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", out.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+out.Filename+`"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(out.Data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out.Data)
}

func (h Handler) publicCV(w http.ResponseWriter, r *http.Request) {
	out, err := h.service.GetPublic(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "", out)
}

func (h Handler) update(w http.ResponseWriter, r *http.Request) {
	userID, cvID, ok := h.userAndCV(w, r)
	if !ok {
		return
	}
	var input UpdateMetaRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.UpdateMeta(r.Context(), userID, cvID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "CV updated successfully", out)
}

func (h Handler) delete(w http.ResponseWriter, r *http.Request) {
	userID, cvID, ok := h.userAndCV(w, r)
	if !ok {
		return
	}
	if err := h.service.Delete(r.Context(), userID, cvID); err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "CV deleted successfully", nil)
}
func (h Handler) duplicate(w http.ResponseWriter, r *http.Request) {
	userID, cvID, ok := h.userAndCV(w, r)
	if !ok {
		return
	}
	out, err := h.service.Duplicate(r.Context(), userID, cvID)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.Created(w, "CV duplicated successfully", out)
}

func (h Handler) publish(w http.ResponseWriter, r *http.Request) {
	userID, cvID, ok := h.userAndCV(w, r)
	if !ok {
		return
	}
	var input PublishRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.Publish(r.Context(), userID, cvID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "CV publish status updated", out)
}

func (h Handler) setTemplate(w http.ResponseWriter, r *http.Request) {
	userID, cvID, ok := h.userAndCV(w, r)
	if !ok {
		return
	}
	var input SetTemplateRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.SetTemplate(r.Context(), userID, cvID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "CV template updated", out)
}

func (h Handler) setTheme(w http.ResponseWriter, r *http.Request) {
	userID, cvID, ok := h.userAndCV(w, r)
	if !ok {
		return
	}
	var input SetThemeRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.SetTheme(r.Context(), userID, cvID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "CV theme updated", out)
}

func (h Handler) updateEditorState(w http.ResponseWriter, r *http.Request) {
	userID, cvID, ok := h.userAndCV(w, r)
	if !ok {
		return
	}
	var input EditorStateRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.UpdateEditorState(r.Context(), userID, cvID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "Editor state updated successfully", out)
}

func (h Handler) upsertProfile(w http.ResponseWriter, r *http.Request) {
	userID, cvID, ok := h.userAndCV(w, r)
	if !ok {
		return
	}
	var input ProfileRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.UpsertProfile(r.Context(), userID, cvID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "Profile updated successfully", out)
}

func (h Handler) createExperience(w http.ResponseWriter, r *http.Request) {
	userID, cvID, ok := h.userAndCV(w, r)
	if !ok {
		return
	}
	var input ExperienceRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.CreateExperience(r.Context(), userID, cvID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.Created(w, "Experience created successfully", out)
}
func (h Handler) updateExperience(w http.ResponseWriter, r *http.Request) {
	userID, cvID, itemID, ok := h.userCVAndItem(w, r)
	if !ok {
		return
	}
	var input ExperienceRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.UpdateExperience(r.Context(), userID, cvID, itemID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "Experience updated successfully", out)
}
func (h Handler) deleteExperience(w http.ResponseWriter, r *http.Request) {
	userID, cvID, itemID, ok := h.userCVAndItem(w, r)
	if !ok {
		return
	}
	if err := h.service.DeleteExperience(r.Context(), userID, cvID, itemID); err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "Experience deleted successfully", nil)
}

func (h Handler) createEducation(w http.ResponseWriter, r *http.Request) {
	userID, cvID, ok := h.userAndCV(w, r)
	if !ok {
		return
	}
	var input EducationRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.CreateEducation(r.Context(), userID, cvID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.Created(w, "Education created successfully", out)
}
func (h Handler) updateEducation(w http.ResponseWriter, r *http.Request) {
	userID, cvID, itemID, ok := h.userCVAndItem(w, r)
	if !ok {
		return
	}
	var input EducationRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.UpdateEducation(r.Context(), userID, cvID, itemID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "Education updated successfully", out)
}
func (h Handler) deleteEducation(w http.ResponseWriter, r *http.Request) {
	userID, cvID, itemID, ok := h.userCVAndItem(w, r)
	if !ok {
		return
	}
	if err := h.service.DeleteEducation(r.Context(), userID, cvID, itemID); err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "Education deleted successfully", nil)
}

func (h Handler) createSkill(w http.ResponseWriter, r *http.Request) {
	userID, cvID, ok := h.userAndCV(w, r)
	if !ok {
		return
	}
	var input SkillRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.CreateSkill(r.Context(), userID, cvID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.Created(w, "Skill created successfully", out)
}
func (h Handler) updateSkill(w http.ResponseWriter, r *http.Request) {
	userID, cvID, itemID, ok := h.userCVAndItem(w, r)
	if !ok {
		return
	}
	var input SkillRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.UpdateSkill(r.Context(), userID, cvID, itemID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "Skill updated successfully", out)
}
func (h Handler) deleteSkill(w http.ResponseWriter, r *http.Request) {
	userID, cvID, itemID, ok := h.userCVAndItem(w, r)
	if !ok {
		return
	}
	if err := h.service.DeleteSkill(r.Context(), userID, cvID, itemID); err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "Skill deleted successfully", nil)
}

func (h Handler) createProject(w http.ResponseWriter, r *http.Request) {
	userID, cvID, ok := h.userAndCV(w, r)
	if !ok {
		return
	}
	var input ProjectRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.CreateProject(r.Context(), userID, cvID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.Created(w, "Project created successfully", out)
}
func (h Handler) updateProject(w http.ResponseWriter, r *http.Request) {
	userID, cvID, itemID, ok := h.userCVAndItem(w, r)
	if !ok {
		return
	}
	var input ProjectRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.UpdateProject(r.Context(), userID, cvID, itemID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "Project updated successfully", out)
}
func (h Handler) deleteProject(w http.ResponseWriter, r *http.Request) {
	userID, cvID, itemID, ok := h.userCVAndItem(w, r)
	if !ok {
		return
	}
	if err := h.service.DeleteProject(r.Context(), userID, cvID, itemID); err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "Project deleted successfully", nil)
}

func (h Handler) createCertificate(w http.ResponseWriter, r *http.Request) {
	userID, cvID, ok := h.userAndCV(w, r)
	if !ok {
		return
	}
	var input CertificateRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.CreateCertificate(r.Context(), userID, cvID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.Created(w, "Certificate created successfully", out)
}
func (h Handler) updateCertificate(w http.ResponseWriter, r *http.Request) {
	userID, cvID, itemID, ok := h.userCVAndItem(w, r)
	if !ok {
		return
	}
	var input CertificateRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.UpdateCertificate(r.Context(), userID, cvID, itemID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "Certificate updated successfully", out)
}
func (h Handler) deleteCertificate(w http.ResponseWriter, r *http.Request) {
	userID, cvID, itemID, ok := h.userCVAndItem(w, r)
	if !ok {
		return
	}
	if err := h.service.DeleteCertificate(r.Context(), userID, cvID, itemID); err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "Certificate deleted successfully", nil)
}

func (h Handler) userID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	userID, ok := appmw.UserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, response.CodeUnauthorized, "Authentication required", nil)
		return uuid.Nil, false
	}
	return userID, true
}

func (h Handler) userAndCV(w http.ResponseWriter, r *http.Request) (uuid.UUID, uuid.UUID, bool) {
	userID, ok := h.userID(w, r)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}
	cvID, err := httpx.UUIDParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, response.CodeValidationError, "Invalid CV id", nil)
		return uuid.Nil, uuid.Nil, false
	}
	return userID, cvID, true
}

func (h Handler) userCVAndItem(w http.ResponseWriter, r *http.Request) (uuid.UUID, uuid.UUID, uuid.UUID, bool) {
	userID, cvID, ok := h.userAndCV(w, r)
	if !ok {
		return uuid.Nil, uuid.Nil, uuid.Nil, false
	}
	itemID, err := httpx.UUIDParam(r, "itemID")
	if err != nil {
		response.Error(w, http.StatusBadRequest, response.CodeValidationError, "Invalid item id", nil)
		return uuid.Nil, uuid.Nil, uuid.Nil, false
	}
	return userID, cvID, itemID, true
}

func (h Handler) decodeAndValidate(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	if err := httpx.DecodeJSON(r, dst); err != nil {
		response.Error(w, http.StatusBadRequest, response.CodeValidationError, "Invalid request body", nil)
		return false
	}
	if errs := h.validator.Validate(dst); errs != nil {
		response.Error(w, http.StatusBadRequest, response.CodeValidationError, "Validation failed", errs)
		return false
	}
	return true
}

func (h Handler) writeError(w http.ResponseWriter, err error) {
	status, code, message := apperr.ToHTTP(err)
	response.Error(w, status, code, message, nil)
}
