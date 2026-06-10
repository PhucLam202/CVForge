# CVForge API SRS

## 1. Purpose

Backend API for an AI CV builder.

This document summarizes the available endpoints, request data, response shape, and core business rules.

## 2. Base Information

- Base URL: `http://localhost:8080/api/v1`
- Response format: JSON envelope
- Auth: Bearer access token for private routes

### Standard Success Envelope

```json
{
  "success": true,
  "message": "...",
  "data": {}
}
```

### Standard Error Envelope

```json
{
  "success": false,
  "code": "VALIDATION_ERROR",
  "message": "...",
  "errors": []
}
```

## 3. Common Error Codes

- `VALIDATION_ERROR`
- `UNAUTHORIZED`
- `FORBIDDEN`
- `NOT_FOUND`
- `CONFLICT`
- `RATE_LIMITED`
- `AI_PROVIDER_ERROR`
- `INTERNAL_SERVER_ERROR`

## 4. Auth Rules

- Private routes require `Authorization: Bearer <access_token>`
- Access token is short-lived
- Refresh token is used only on refresh endpoint
- Auth middleware stores `userID` in request context

## 5. Data Models

### Auth

#### RegisterRequest
```json
{
  "email": "user@example.com",
  "password": "password123",
  "fullName": "John Doe"
}
```

#### LoginRequest
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

#### RefreshRequest
```json
{
  "refreshToken": "..."
}
```

### CV

#### CreateRequest
```json
{
  "title": "Backend CV",
  "targetRole": "Backend Engineer",
  "targetLevel": "junior",
  "targetCountry": "VN",
  "language": "en"
}
```

#### UpdateMetaRequest
```json
{
  "title": "Updated title",
  "targetRole": "Backend Engineer",
  "targetLevel": "middle",
  "targetCountry": "VN",
  "language": "en"
}
```

#### EditorStateRequest
```json
{
  "sectionOrder": ["summary", "experience", "projects"],
  "sectionDisplayById": {
    "summary": "compactList",
    "experience": "cards"
  },
  "layoutDensity": "comfortable",
  "headerLayout": "stacked",
  "pageLayout": "a4",
  "textStyles": {},
  "fontFamily": "Hanken Grotesk",
  "version": 3
}
```

#### PublishRequest
```json
{
  "isPublic": true
}
```

#### ProfileRequest
```json
{
  "fullName": "John Doe",
  "headline": "Go Backend Engineer",
  "email": "john@example.com",
  "phone": "+84900000000",
  "location": "Ho Chi Minh City",
  "linkedinUrl": "https://linkedin.com/in/john",
  "githubUrl": "https://github.com/john",
  "portfolioUrl": "https://john.dev",
  "summary": "..."
}
```

#### ExperienceRequest
```json
{
  "company": "ABC Tech",
  "position": "Backend Engineer",
  "location": "HCMC",
  "startDate": "2023-01-01T00:00:00Z",
  "endDate": null,
  "isCurrent": true,
  "description": "...",
  "achievements": ["..."],
  "techStack": ["Go", "PostgreSQL"],
  "sortOrder": 1
}
```

#### EducationRequest
```json
{
  "school": "University A",
  "degree": "Bachelor",
  "fieldOfStudy": "Computer Science",
  "startDate": "2019-09-01T00:00:00Z",
  "endDate": "2023-06-01T00:00:00Z",
  "description": "...",
  "sortOrder": 1
}
```

#### SkillRequest
```json
{
  "name": "Go",
  "category": "Backend",
  "level": "advanced",
  "sortOrder": 1
}
```

#### ProjectRequest
```json
{
  "name": "CV Builder",
  "description": "...",
  "role": "Backend",
  "techStack": ["Go", "PostgreSQL"],
  "projectUrl": "https://example.com",
  "githubUrl": "https://github.com/example",
  "highlights": ["..."],
  "sortOrder": 1
}
```

#### CertificateRequest
```json
{
  "name": "AWS Certified",
  "issuer": "Amazon",
  "issuedDate": "2024-01-01T00:00:00Z",
  "credentialUrl": "https://example.com",
  "description": "...",
  "sortOrder": 1
}
```

### AI Review

#### Create AI Review Request
```json
{
  "targetRole": "Backend Engineer",
  "targetLevel": "junior",
  "targetCountry": "VN",
  "language": "en"
}
```

## 6. Response Data Shapes

### AuthResponse
```json
{
  "user": {
    "id": "uuid",
    "email": "user@example.com",
    "fullName": "John Doe"
  },
  "accessToken": "...",
  "refreshToken": "..."
}
```

### CV
```json
{
  "id": "uuid",
  "title": "Backend CV",
  "slug": "backend-cv",
  "targetRole": "Backend Engineer",
  "targetLevel": "junior",
  "targetCountry": "VN",
  "language": "en",
  "templateCode": "modern-01",
  "themeColor": "blue",
  "coverImageUrl": "https://example.com/cover.png",
  "isPublic": false,
  "version": 3,
  "createdAt": "...",
  "updatedAt": "..."
}
```

### EditorState
```json
{
  "sectionOrder": ["summary", "experience", "projects"],
  "sectionDisplayById": {
    "summary": "compactList",
    "experience": "cards"
  },
  "layoutDensity": "comfortable",
  "headerLayout": "stacked",
  "pageLayout": "a4",
  "textStyles": {},
  "fontFamily": "Hanken Grotesk",
  "createdAt": "...",
  "updatedAt": "..."
}
```

### FullCV
```json
{
  "cv": {},
  "profile": {},
  "editorState": {},
  "experiences": [],
  "educations": [],
  "skills": [],
  "projects": [],
  "certificates": []
}
```

### Template
```json
{
  "id": "uuid",
  "code": "modern-01",
  "name": "Modern",
  "description": "...",
  "previewImageUrl": "/templates/modern-01.png",
  "supportedColors": ["blue", "green"],
  "isActive": true,
  "createdAt": "...",
  "updatedAt": "..."
}
```

### Review
```json
{
  "id": "uuid",
  "cvId": "uuid",
  "status": "completed",
  "overallScore": 78,
  "atsScore": 72,
  "clarityScore": 80,
  "impactScore": 70,
  "structureScore": 85,
  "keywordScore": 68,
  "grammarScore": 90,
  "feedback": {},
  "cvSnapshot": {},
  "errorMessage": null,
  "createdAt": "...",
  "completedAt": "..."
}
```

## 7. Endpoint Spec

### Health

#### `GET /health`

Purpose:
- verify API process is alive

Response:
```json
{
  "success": true,
  "message": "OK",
  "data": {
    "service": "cvforge-api",
    "version": "1.0.0"
  }
}
```

### Auth

#### `POST /auth/register`

Body:
- `email` required, valid email, max 255
- `password` required, min 8
- `fullName` optional, max 255

Response:
- 201 Created
- AuthResponse

Business rules:
- email must be unique
- password is hashed before storing
- token pair is created after registration

#### `POST /auth/login`

Body:
- `email` required
- `password` required

Response:
- 200 OK
- AuthResponse

Business rules:
- invalid email/password returns unauthorized

#### `POST /auth/refresh`

Body:
- `refreshToken` required

Response:
- 200 OK
- TokenPair

Business rules:
- refresh token must be valid JWT
- refresh token must exist in DB by hash
- old refresh token gets revoked

#### `GET /auth/me`

Auth:
- access token required

Response:
- 200 OK
- AuthUser

### Templates

#### `GET /templates`

Response:
- 200 OK
- array of active templates

Business rules:
- returns only active templates

### Public CV

#### `GET /public/cvs/{slug}`

Path params:
- `slug` required

Response:
- 200 OK
- FullCV

Business rules:
- only public CVs are returned

### CV Private

All endpoints below require access token.

#### `POST /cvs`

Body:
- `title` required
- `targetRole` optional
- `targetLevel` optional, one of `intern|fresher|junior|middle|senior`
- `targetCountry` optional
- `language` optional, `en|vi`

Response:
- 201 Created
- CV

Business rules:
- slug is generated automatically
- default template is `modern-01`
- default theme color is `blue`
- empty profile row is created automatically

#### `GET /cvs`

Query params:
- `page` optional, default 1
- `limit` optional, default 10, max 100
- `search` optional

Response:
- 200 OK
- paginated list of CV

#### `GET /cvs/{id}`

Response:
- 200 OK
- FullCV

Business rules:
- only owner can access

#### `POST /cvs/export-pdf`

Body:
```json
{ "cvIds": ["uuid"] }
```

Response:
- 200 OK
- binary ZIP file (`application/zip`)
- `Content-Disposition: attachment; filename="cvs-export.zip"`

Business rules:
- only private CVs owned by the current user can be exported
- selected CV ids are exported as separate PDF files inside the ZIP archive
- request must include 1..20 CV ids
- if any selected CV is not found or not owned by the user, the export fails

#### `PUT /cvs/{id}`

Body:
- `title` required
- `targetRole` optional
- `targetLevel` optional
- `targetCountry` optional
- `language` required

Response:
- 200 OK
- CV

#### `DELETE /cvs/{id}`

Response:
- 200 OK

Business rules:
- soft delete

#### `POST /cvs/{id}/duplicate`

Response:
- 201 Created
- new CV

Business rules:
- duplicates profile, editor state, and all sections

#### `PUT /cvs/{id}/publish`

Body:
```json
{ "isPublic": true }
```

Response:
- 200 OK
- CV

Business rules:
- publishing requires profile full name
- publishing requires at least one contact method

#### `PUT /cvs/{id}/template`

Body:
```json
{ "templateCode": "modern-01" }
```

Response:
- 200 OK
- CV

Business rules:
- template must exist and be active

#### `PUT /cvs/{id}/theme`

Body:
```json
{ "themeColor": "blue" }
```

Response:
- 200 OK
- CV

Business rules:
- theme color must be supported by selected template

#### `PUT /cvs/{id}/editor-state`

Body:
- `EditorStateRequest`

Response:
- 200 OK
- Editor state

Business rules:
- update uses CV version to prevent stale writes
- editor state is persisted separately from CV metadata

#### `PUT /cvs/{id}/profile`

Body:
- `ProfileRequest`

Response:
- 200 OK
- Profile

#### Experiences

- `POST /cvs/{id}/experiences`
- `PUT /cvs/{id}/experiences/{itemID}`
- `DELETE /cvs/{id}/experiences/{itemID}`

Rules:
- `company` and `position` required
- `isCurrent=true` cannot have `endDate`
- JSON array fields must be valid arrays

#### Educations

- `POST /cvs/{id}/educations`
- `PUT /cvs/{id}/educations/{itemID}`
- `DELETE /cvs/{id}/educations/{itemID}`

Rules:
- `school` required

#### Skills

- `POST /cvs/{id}/skills`
- `PUT /cvs/{id}/skills/{itemID}`
- `DELETE /cvs/{id}/skills/{itemID}`

Rules:
- `name` required
- `level` must be valid if provided

#### Projects

- `POST /cvs/{id}/projects`
- `PUT /cvs/{id}/projects/{itemID}`
- `DELETE /cvs/{id}/projects/{itemID}`

Rules:
- `name` required
- `techStack` and `highlights` must be valid arrays when provided

#### Certificates

- `POST /cvs/{id}/certificates`
- `PUT /cvs/{id}/certificates/{itemID}`
- `DELETE /cvs/{id}/certificates/{itemID}`

Rules:
- `name` required

### AI Review

All endpoints below require access token.

#### `POST /cvs/{id}/ai-review`

Body:
- `targetRole` required
- `targetLevel` required, one of `intern|fresher|junior|middle|senior`
- `targetCountry` required
- `language` required, `en|vi`

Response:
- 200 OK
- Review

Business rules:
- daily quota enforced
- CV must have profile + enough content
- review snapshot is stored
- AI result scores must be 0..100
- AI feedback must be valid JSON

#### `GET /cvs/{id}/ai-reviews`

Query params:
- `page` optional
- `limit` optional

Response:
- 200 OK
- list of reviews for that CV

#### `GET /ai-reviews/{reviewID}`

Response:
- 200 OK
- Review

Business rules:
- only owner can access

## 8. Recommended Run Order

```sh
cp .env.example .env
make docker-up
make migrate-up
make sqlc
make seed
make run
```

## 9. Notes for Learning Go

- `handler` = HTTP boundary
- `service` = business rules
- `repository` = DB adapter
- `types.go` = request/response DTOs
- `context.Context` carries cancellation and auth user ID
- `sqlc` removes handwritten SQL from runtime code
