# PRD Backend — AI CV Builder Platform

## 1. Tên dự án

**Tên kỹ thuật:** AI CV Builder Backend
**Tên sản phẩm tạm:** CVForge AI

---

## 2. Mục tiêu dự án

Xây dựng backend bằng **Go** cho một nền tảng tạo CV online, cho phép người dùng:

- Đăng ký / đăng nhập
- Tạo nhiều CV
- Nhập dữ liệu CV theo từng section
- Chọn template CV
- Chọn màu theme
- Public CV bằng link riêng
- Gửi CV cho AI chấm điểm theo chuẩn CV quốc tế
- Xem lịch sử review AI

Mục tiêu chính là **học Go backend thực chiến**, nên backend cần có đủ các phần:

- REST API
- PostgreSQL
- Authentication
- Authorization ownership
- Migration
- Seed data
- Transaction
- JSONB
- AI integration
- Error handling
- Logging
- Docker
- Testing cơ bản

---

## 3. Tech stack backend

### Core stack

| Thành phần | Công nghệ |
|---|---|
| Language | Go |
| Database | PostgreSQL |
| API style | REST API |
| Auth | JWT + Refresh Token |
| Migration | golang-migrate |
| SQL | pgx + sqlc |
| Router | chi |
| Logger | slog |
| Validation | go-playground/validator |
| Password hash | bcrypt |
| UUID | google/uuid |
| Config | env |
| Container | Docker + Docker Compose |

### Lý do chọn stack

- **chi**: nhẹ, gần `net/http`, học Go tốt.
- **pgx**: PostgreSQL driver mạnh.
- **sqlc**: viết SQL thật, generate Go type-safe code.
- **golang-migrate**: quản lý version database chuyên nghiệp.
- **slog**: logger built-in, đủ dùng cho project này.

---

## 4. Phạm vi MVP

### In scope

MVP backend cần có:

1. Auth
2. User profile basic
3. CV management
4. CV sections
5. Template management
6. Theme color
7. Public CV API
8. AI CV review
9. AI review history
10. Seed demo data

### Out of scope ở MVP

Chưa cần làm ngay:

- Payment
- Subscription
- Upload file
- Export PDF
- Custom domain
- Team workspace
- Admin panel hệ thống
- Real-time collaboration
- Email verification
- OAuth Google login

---

## 5. User stories

### Auth

- Là user, tôi muốn đăng ký tài khoản để có thể tạo CV của mình.
- Là user, tôi muốn đăng nhập để quản lý các CV đã tạo.
- Là user, tôi muốn refresh token để không phải login lại liên tục.

### CV Builder

- Là user, tôi muốn tạo nhiều CV khác nhau cho nhiều vị trí khác nhau.
- Là user, tôi muốn chỉnh sửa profile, summary, experience, education, skill, project, certificate.
- Là user, tôi muốn chọn template và màu sắc cho CV.
- Là user, tôi muốn bật/tắt trạng thái public của CV.
- Là user, tôi muốn duplicate một CV cũ để tạo phiên bản mới nhanh hơn.

### Public CV

- Là visitor, tôi muốn xem CV public bằng một link đẹp.
- Là user, tôi muốn chia sẻ CV bằng slug riêng.

### AI Review

- Là user, tôi muốn AI chấm điểm CV của tôi.
- Là user, tôi muốn biết CV của tôi yếu ở đâu.
- Là user, tôi muốn nhận gợi ý rewrite nội dung CV.
- Là user, tôi muốn xem lại lịch sử các lần AI review.

---

## 6. Role và quyền

MVP chỉ cần 2 loại:

- Guest
- Authenticated User

### Guest có thể

- Xem public CV nếu CV đang public
- Register
- Login

### Authenticated User có thể

- Tạo CV
- Xem danh sách CV của mình
- Sửa CV của mình
- Xóa CV của mình
- Public/unpublic CV của mình
- Chọn template/theme
- Gửi CV của mình cho AI review
- Xem lịch sử AI review của CV mình

### Rule quan trọng

User không được thao tác CV của người khác.

```txt
current_user.id == cv.user_id
```

---

## 7. Backend modules

Backend nên chia module như sau:

- auth
- user
- cv
- cv_profile
- cv_experience
- cv_education
- cv_skill
- cv_project
- cv_certificate
- template
- public_cv
- ai_review

### Structure gợi ý

```txt
backend/
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── config/
│   ├── database/
│   ├── server/
│   ├── middleware/
│   ├── response/
│   ├── validator/
│   │
│   ├── auth/
│   ├── user/
│   ├── cv/
│   ├── template/
│   ├── publiccv/
│   └── aireview/
│
├── queries/
├── migrations/
├── seeds/
├── pkg/
│   ├── jwt/
│   ├── password/
│   ├── slug/
│   └── ai/
│
├── docker-compose.yml
├── Dockerfile
├── Makefile
├── sqlc.yaml
└── go.mod
```

---

## 8. Data model overview

Main tables:

- users
- refresh_tokens
- cvs
- cv_profiles
- cv_experiences
- cv_educations
- cv_skills
- cv_projects
- cv_certificates
- templates
- ai_reviews
- ai_usage_logs

---

## 9. Database schema draft

### 9.1 users

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    full_name VARCHAR(255),
    avatar_url TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP NULL
);
```

### 9.2 refresh_tokens

```sql
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    revoked_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

### 9.3 cvs

```sql
CREATE TABLE cvs (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    title VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL UNIQUE,

    target_role VARCHAR(255),
    target_level VARCHAR(50),
    target_country VARCHAR(100),
    language VARCHAR(20) DEFAULT 'en',

    template_code VARCHAR(100) NOT NULL DEFAULT 'modern-01',
    theme_color VARCHAR(50) NOT NULL DEFAULT 'blue',

    is_public BOOLEAN NOT NULL DEFAULT false,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP NULL
);
```

### 9.4 cv_profiles

```sql
CREATE TABLE cv_profiles (
    id UUID PRIMARY KEY,
    cv_id UUID NOT NULL UNIQUE REFERENCES cvs(id) ON DELETE CASCADE,

    full_name VARCHAR(255),
    headline VARCHAR(255),
    email VARCHAR(255),
    phone VARCHAR(100),
    location VARCHAR(255),
    linkedin_url TEXT,
    github_url TEXT,
    portfolio_url TEXT,
    summary TEXT,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

### 9.5 cv_experiences

```sql
CREATE TABLE cv_experiences (
    id UUID PRIMARY KEY,
    cv_id UUID NOT NULL REFERENCES cvs(id) ON DELETE CASCADE,

    company VARCHAR(255) NOT NULL,
    position VARCHAR(255) NOT NULL,
    location VARCHAR(255),
    start_date DATE,
    end_date DATE,
    is_current BOOLEAN DEFAULT false,

    description TEXT,
    achievements JSONB DEFAULT '[]'::jsonb,
    tech_stack JSONB DEFAULT '[]'::jsonb,

    sort_order INT DEFAULT 0,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP NULL
);
```

### 9.6 cv_educations

```sql
CREATE TABLE cv_educations (
    id UUID PRIMARY KEY,
    cv_id UUID NOT NULL REFERENCES cvs(id) ON DELETE CASCADE,

    school VARCHAR(255) NOT NULL,
    degree VARCHAR(255),
    field_of_study VARCHAR(255),
    start_date DATE,
    end_date DATE,
    description TEXT,

    sort_order INT DEFAULT 0,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP NULL
);
```

### 9.7 cv_skills

```sql
CREATE TABLE cv_skills (
    id UUID PRIMARY KEY,
    cv_id UUID NOT NULL REFERENCES cvs(id) ON DELETE CASCADE,

    name VARCHAR(100) NOT NULL,
    category VARCHAR(100),
    level VARCHAR(50),
    sort_order INT DEFAULT 0,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP NULL
);
```

### 9.8 cv_projects

```sql
CREATE TABLE cv_projects (
    id UUID PRIMARY KEY,
    cv_id UUID NOT NULL REFERENCES cvs(id) ON DELETE CASCADE,

    name VARCHAR(255) NOT NULL,
    description TEXT,
    role VARCHAR(255),
    tech_stack JSONB DEFAULT '[]'::jsonb,
    project_url TEXT,
    github_url TEXT,
    highlights JSONB DEFAULT '[]'::jsonb,

    sort_order INT DEFAULT 0,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP NULL
);
```

### 9.9 cv_certificates

```sql
CREATE TABLE cv_certificates (
    id UUID PRIMARY KEY,
    cv_id UUID NOT NULL REFERENCES cvs(id) ON DELETE CASCADE,

    name VARCHAR(255) NOT NULL,
    issuer VARCHAR(255),
    issued_date DATE,
    credential_url TEXT,
    description TEXT,

    sort_order INT DEFAULT 0,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP NULL
);
```

### 9.10 templates

```sql
CREATE TABLE templates (
    id UUID PRIMARY KEY,
    code VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    preview_image_url TEXT,
    supported_colors JSONB DEFAULT '[]'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT true,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

Seed template:

- modern-01
- classic-01
- minimal-01
- developer-01

### 9.11 ai_reviews

```sql
CREATE TABLE ai_reviews (
    id UUID PRIMARY KEY,
    cv_id UUID NOT NULL REFERENCES cvs(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    status VARCHAR(50) NOT NULL DEFAULT 'pending',

    overall_score INT,
    ats_score INT,
    clarity_score INT,
    impact_score INT,
    structure_score INT,
    keyword_score INT,
    grammar_score INT,

    feedback_json JSONB,
    cv_snapshot_json JSONB,
    raw_ai_response TEXT,
    error_message TEXT,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMP NULL
);
```

Status:

- pending
- processing
- completed
- failed

### 9.12 ai_usage_logs

```sql
CREATE TABLE ai_usage_logs (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    cv_id UUID REFERENCES cvs(id) ON DELETE SET NULL,
    action VARCHAR(100) NOT NULL,
    provider VARCHAR(100),
    model VARCHAR(100),
    input_tokens INT DEFAULT 0,
    output_tokens INT DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

---

## 10. API response standard

### Success response

```json
{
  "success": true,
  "message": "CV created successfully",
  "data": {}
}
```

### Error response

```json
{
  "success": false,
  "message": "Validation failed",
  "errors": [
    {
      "field": "title",
      "message": "title is required"
    }
  ]
}
```

### Pagination response

```json
{
  "success": true,
  "data": {
    "items": [],
    "meta": {
      "page": 1,
      "limit": 10,
      "total": 50,
      "totalPages": 5
    }
  }
}
```

---

## 11. API endpoints

### 11.1 Health

#### GET `/api/v1/health`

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

---

### 11.2 Auth

#### POST `/api/v1/auth/register`

Request:

```json
{
  "email": "demo@cvforge.dev",
  "password": "<your-demo-password>",
  "fullName": "Lam Thanh Phuc"
}
```

Rules:

- email required
- email unique
- password min 8 chars
- fullName optional

Response:

```json
{
  "success": true,
  "message": "Registered successfully",
  "data": {
    "user": {
      "id": "uuid",
      "email": "demo@cvforge.dev",
      "fullName": "Lam Thanh Phuc"
    },
    "accessToken": "jwt",
    "refreshToken": "token"
  }
}
```

#### POST `/api/v1/auth/login`

Request:

```json
{
  "email": "demo@cvforge.dev",
  "password": "<your-demo-password>"
}
```

Response:

```json
{
  "success": true,
  "message": "Logged in successfully",
  "data": {
    "accessToken": "jwt",
    "refreshToken": "token",
    "user": {
      "id": "uuid",
      "email": "demo@cvforge.dev",
      "fullName": "Lam Thanh Phuc"
    }
  }
}
```

#### POST `/api/v1/auth/refresh`

Request:

```json
{
  "refreshToken": "token"
}
```

Response:

```json
{
  "success": true,
  "message": "Token refreshed successfully",
  "data": {
    "accessToken": "new-jwt",
    "refreshToken": "new-refresh-token"
  }
}
```

#### GET `/api/v1/auth/me`

Header:

```txt
Authorization: Bearer <access_token>
```

Response:

```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "email": "demo@cvforge.dev",
    "fullName": "Lam Thanh Phuc"
  }
}
```

---

### 11.3 CV Management

#### POST `/api/v1/cvs`

Create CV.

Request:

```json
{
  "title": "Backend Developer CV",
  "targetRole": "Backend Developer",
  "targetLevel": "junior",
  "targetCountry": "Singapore",
  "language": "en"
}
```

Business rules:

- User must login
- title required
- slug auto generate from title
- slug must be unique globally
- default templateCode = modern-01
- default themeColor = blue
- default isPublic = false
- auto create empty cv_profile

Response:

```json
{
  "success": true,
  "message": "CV created successfully",
  "data": {
    "id": "uuid",
    "title": "Backend Developer CV",
    "slug": "backend-developer-cv",
    "templateCode": "modern-01",
    "themeColor": "blue",
    "isPublic": false
  }
}
```

#### GET `/api/v1/cvs`

List current user's CVs.

Query:

```txt
?page=1&limit=10&search=backend
```

#### GET `/api/v1/cvs/:id`

Get full CV detail for editing.

Business rules:

- User must own this CV
- Deleted CV cannot be returned

#### PUT `/api/v1/cvs/:id`

Update CV meta.

Business rules:

- User must own CV
- If title changes, do not auto-change slug by default
- Slug should be stable after creation

#### DELETE `/api/v1/cvs/:id`

Soft delete CV.

Business rules:

- User must own CV
- Set `deleted_at = now()`
- Public API should not show deleted CV

#### POST `/api/v1/cvs/:id/duplicate`

Duplicate CV.

Business rules:

- User must own source CV
- Copy all sections
- New title = old title + `Copy`
- New slug generated unique
- `is_public = false`
- Use database transaction

---

### 11.4 CV Profile Section

#### PUT `/api/v1/cvs/:id/profile`

Request:

```json
{
  "fullName": "Lam Thanh Phuc",
  "headline": "Backend Developer",
  "email": "lam@example.com",
  "phone": "+84xxxxxxxxx",
  "location": "Ho Chi Minh City, Vietnam",
  "linkedinUrl": "https://linkedin.com/in/example",
  "githubUrl": "https://github.com/example",
  "portfolioUrl": "https://example.dev",
  "summary": "Backend developer with experience in Go, NestJS, PostgreSQL and payment integrations."
}
```

Business rules:

- User must own CV
- Profile is one-to-one with CV
- Upsert behavior: create if missing, update if exists

---

### 11.5 Experiences

Endpoints:

```txt
POST   /api/v1/cvs/:id/experiences
PUT    /api/v1/cvs/:id/experiences/:experienceId
DELETE /api/v1/cvs/:id/experiences/:experienceId
```

Create request:

```json
{
  "company": "ABC Company",
  "position": "Backend Developer",
  "location": "Ho Chi Minh City",
  "startDate": "2024-01-01",
  "endDate": null,
  "isCurrent": true,
  "description": "Worked on payment and e-invoice systems.",
  "achievements": [
    "Integrated VietQR payment flow with banking APIs",
    "Built e-invoice integration with external providers"
  ],
  "techStack": ["NestJS", "PostgreSQL", "Redis", "Docker"],
  "sortOrder": 1
}
```

Rules:

- company required
- position required
- if `isCurrent = true`, `endDate` should be null
- achievements should be array
- techStack should be array
- Experience must belong to CV

---

### 11.6 Educations

Endpoints:

```txt
POST   /api/v1/cvs/:id/educations
PUT    /api/v1/cvs/:id/educations/:educationId
DELETE /api/v1/cvs/:id/educations/:educationId
```

Create request:

```json
{
  "school": "University Name",
  "degree": "Bachelor",
  "fieldOfStudy": "Software Engineering",
  "startDate": "2020-01-01",
  "endDate": "2024-01-01",
  "description": "Relevant coursework: Database, Distributed Systems",
  "sortOrder": 1
}
```

---

### 11.7 Skills

Endpoints:

```txt
POST   /api/v1/cvs/:id/skills
PUT    /api/v1/cvs/:id/skills/:skillId
DELETE /api/v1/cvs/:id/skills/:skillId
```

Create request:

```json
{
  "name": "Go",
  "category": "Backend",
  "level": "Intermediate",
  "sortOrder": 1
}
```

Rules:

- name required
- category optional
- category examples: Backend, Frontend, Database, DevOps, Cloud, AI Tools

---

### 11.8 Projects

Endpoints:

```txt
POST   /api/v1/cvs/:id/projects
PUT    /api/v1/cvs/:id/projects/:projectId
DELETE /api/v1/cvs/:id/projects/:projectId
```

Create request:

```json
{
  "name": "AI CV Builder",
  "description": "A platform for creating and reviewing CVs using AI.",
  "role": "Backend Developer",
  "techStack": ["Go", "PostgreSQL", "Next.js", "Docker"],
  "projectUrl": "https://demo.com",
  "githubUrl": "https://github.com/example/ai-cv-builder",
  "highlights": [
    "Designed REST APIs with Go and PostgreSQL",
    "Implemented AI resume scoring module"
  ],
  "sortOrder": 1
}
```

---

### 11.9 Certificates

Endpoints:

```txt
POST   /api/v1/cvs/:id/certificates
PUT    /api/v1/cvs/:id/certificates/:certificateId
DELETE /api/v1/cvs/:id/certificates/:certificateId
```

Create request:

```json
{
  "name": "Polkadot Blockchain Academy",
  "issuer": "Polkadot",
  "issuedDate": "2025-07-01",
  "credentialUrl": "https://example.com/cert",
  "description": "Completed blockchain academy course.",
  "sortOrder": 1
}
```

---

### 11.10 Template APIs

#### GET `/api/v1/templates`

Response:

```json
{
  "success": true,
  "data": [
    {
      "code": "modern-01",
      "name": "Modern",
      "description": "Modern CV layout for tech roles",
      "previewImageUrl": "/templates/modern-01.png",
      "supportedColors": ["blue", "green", "purple", "black"]
    }
  ]
}
```

#### PUT `/api/v1/cvs/:id/template`

Request:

```json
{
  "templateCode": "modern-01"
}
```

Rules:

- User must own CV
- Template must exist
- Template must be active

#### PUT `/api/v1/cvs/:id/theme`

Request:

```json
{
  "themeColor": "blue"
}
```

Rules:

- User must own CV
- Color must be supported by selected template

---

### 11.11 Public CV API

#### GET `/api/v1/public/cvs/:slug`

Response:

```json
{
  "success": true,
  "data": {
    "cv": {
      "title": "Backend Developer CV",
      "targetRole": "Backend Developer",
      "templateCode": "modern-01",
      "themeColor": "blue"
    },
    "profile": {
      "fullName": "Lam Thanh Phuc",
      "headline": "Backend Developer",
      "email": "lam@example.com",
      "location": "Ho Chi Minh City, Vietnam",
      "summary": "Backend developer..."
    },
    "experiences": [],
    "educations": [],
    "skills": [],
    "projects": [],
    "certificates": []
  }
}
```

Rules:

- CV must be public
- CV must not be deleted
- Do not expose user password, internal user_id, deleted_at

#### PUT `/api/v1/cvs/:id/publish`

Request:

```json
{
  "isPublic": true
}
```

Rules:

- User must own CV
- Public CV needs at least profile.fullName
- Public CV needs at least one contact method: email, linkedinUrl, githubUrl, or portfolioUrl

---

### 11.12 AI Review

#### POST `/api/v1/cvs/:id/ai-review`

Create AI review.

Request:

```json
{
  "targetRole": "Backend Developer",
  "targetLevel": "junior",
  "targetCountry": "Singapore",
  "language": "en"
}
```

Business rules:

- User must own CV
- CV must have enough data to review
- Create `cv_snapshot_json` before sending to AI
- Store review result
- Free limit: 3 AI reviews/day/user

MVP có thể chạy sync:

```txt
Client request
  -> Backend call AI
  -> Backend wait response
  -> Save result
  -> Return result
```

Later upgrade async:

```txt
Client request
  -> Create review pending
  -> Goroutine process AI
  -> Client polling review status
```

Response:

```json
{
  "success": true,
  "message": "AI review completed",
  "data": {
    "id": "review-uuid",
    "status": "completed",
    "overallScore": 78,
    "atsScore": 72,
    "clarityScore": 80,
    "impactScore": 70,
    "structureScore": 85,
    "keywordScore": 68,
    "grammarScore": 90,
    "feedback": {
      "summary": "Your CV is clear but needs stronger measurable achievements.",
      "strengths": [
        "Clear technical stack",
        "Relevant backend experience"
      ],
      "weaknesses": [
        "Achievements lack measurable impact",
        "Summary section is too generic"
      ],
      "sectionFeedback": {
        "summary": [
          "Make the summary more role-specific."
        ],
        "experience": [
          "Add metrics to your achievements."
        ]
      },
      "rewriteSuggestions": [
        {
          "section": "experience",
          "before": "Worked on payment integration.",
          "after": "Integrated VietQR and OCB payment APIs to support merchant transaction flows across POS systems."
        }
      ],
      "finalAdvice": "Focus on measurable business impact and role-specific keywords."
    }
  }
}
```

#### GET `/api/v1/cvs/:id/ai-reviews`

List AI review history.

#### GET `/api/v1/ai-reviews/:reviewId`

Get review detail.

Rules:

- User must own review

---

## 12. AI review rubric

AI phải chấm theo các tiêu chí:

1. Overall Score
2. ATS Compatibility
3. Clarity
4. Impact
5. Structure
6. Keyword Relevance
7. Grammar

### Score meaning

| Score | Meaning |
|---|---|
| 90 - 100 | Excellent |
| 80 - 89 | Strong |
| 70 - 79 | Good but needs improvement |
| 60 - 69 | Weak |
| Below 60 | Needs major rewrite |

---

## 13. AI prompt format

Backend build prompt từ structured CV data.

```txt
You are an expert international resume reviewer.

Review this CV based on international resume standards.

Target role: {{targetRole}}
Target level: {{targetLevel}}
Target country: {{targetCountry}}
Language: {{language}}

Evaluate the CV using the following criteria:
- ATS compatibility
- Clarity
- Measurable impact
- Structure
- Keyword relevance
- Grammar and tone

Return only valid JSON with this exact structure:

{
  "overallScore": number,
  "atsScore": number,
  "clarityScore": number,
  "impactScore": number,
  "structureScore": number,
  "keywordScore": number,
  "grammarScore": number,
  "summary": string,
  "strengths": string[],
  "weaknesses": string[],
  "sectionFeedback": {
    "profile": string[],
    "summary": string[],
    "experience": string[],
    "education": string[],
    "skills": string[],
    "projects": string[],
    "certificates": string[]
  },
  "rewriteSuggestions": [
    {
      "section": string,
      "before": string,
      "after": string
    }
  ],
  "finalAdvice": string
}

CV data:
{{cvJson}}
```

Backend cần:

- Parse JSON
- Validate score từ 0 đến 100
- Nếu AI trả invalid JSON thì retry 1 lần
- Nếu vẫn fail thì status = failed

---

## 14. Validation rules

### Auth

- email: required, email format
- password: required, min 8

### CV

- title: required, max 255
- targetLevel: intern | fresher | junior | middle | senior
- language: en | vi
- templateCode: must exist
- themeColor: must be supported

### Experience

- company: required
- position: required
- achievements: array
- techStack: array
- if isCurrent true -> endDate should be null

### Skill

- name: required
- level: beginner | intermediate | advanced | expert

### Publish CV

- profile.fullName required
- at least one contact method required

---

## 15. Error codes

Nên chuẩn hóa error internal:

- VALIDATION_ERROR
- UNAUTHORIZED
- FORBIDDEN
- NOT_FOUND
- CONFLICT
- RATE_LIMITED
- AI_PROVIDER_ERROR
- INTERNAL_SERVER_ERROR

Example:

```json
{
  "success": false,
  "message": "You do not have permission to access this CV",
  "code": "FORBIDDEN"
}
```

---

## 16. Business rules quan trọng

### Ownership

Mọi private endpoint `/cvs/:id/...` đều phải check:

```txt
cv.user_id == current_user.id
```

### Slug

- Slug generated from title
- Slug unique globally
- If duplicate, append suffix:
  - backend-developer-cv
  - backend-developer-cv-1
  - backend-developer-cv-2

### Delete

- CV uses soft delete
- Sections can soft delete
- Public API ignores deleted data

### AI review quota

MVP rule:

```txt
Max 3 AI reviews per user per day
```

### CV snapshot

Mỗi AI review phải lưu snapshot:

```txt
cv_snapshot_json = full CV data at review time
```

Lý do:

```txt
User sửa CV sau này thì review cũ vẫn phản ánh nội dung cũ.
```

---

## 17. Seed data

### Seed user

```txt
email: demo@cvforge.dev
password: set via SEED_DEMO_PASSWORD
fullName: Demo User
```

### Seed templates

```json
[
  {
    "code": "modern-01",
    "name": "Modern",
    "supportedColors": ["blue", "green", "purple", "black"]
  },
  {
    "code": "classic-01",
    "name": "Classic",
    "supportedColors": ["black", "blue"]
  },
  {
    "code": "minimal-01",
    "name": "Minimal",
    "supportedColors": ["black", "gray", "blue"]
  },
  {
    "code": "developer-01",
    "name": "Developer",
    "supportedColors": ["blue", "green", "orange"]
  }
]
```

### Seed CV

```txt
Title: Backend Developer CV
Target role: Backend Developer
Target level: Junior
Target country: Singapore
Language: en
Template: modern-01
Theme: blue
Public: true
```

Seed sections:

- Profile
- 2 experiences
- 1 education
- 12 skills
- 3 projects
- 2 certificates
- 1 AI review example

---

## 18. Non-functional requirements

### Security

- Password must be hashed using bcrypt
- JWT secret from env
- Do not log password/token
- Refresh token stored as hash
- Ownership check required
- CORS config from env

### Performance

- Public CV API should return full CV in one call
- Add index on `cvs.slug`
- Add index on `cvs.user_id`
- Add index on section `cv_id`

### Reliability

- Use transaction for duplicate CV
- Use timeout for AI provider call
- Handle AI provider failure
- Graceful shutdown server

### Observability

- Request logging
- Error logging
- AI review status tracking

---

## 19. Indexes nên có

```sql
CREATE INDEX idx_cvs_user_id ON cvs(user_id);
CREATE INDEX idx_cvs_slug ON cvs(slug);
CREATE INDEX idx_cv_experiences_cv_id ON cv_experiences(cv_id);
CREATE INDEX idx_cv_educations_cv_id ON cv_educations(cv_id);
CREATE INDEX idx_cv_skills_cv_id ON cv_skills(cv_id);
CREATE INDEX idx_cv_projects_cv_id ON cv_projects(cv_id);
CREATE INDEX idx_cv_certificates_cv_id ON cv_certificates(cv_id);
CREATE INDEX idx_ai_reviews_cv_id ON ai_reviews(cv_id);
CREATE INDEX idx_ai_reviews_user_id ON ai_reviews(user_id);
```

---

## 20. Environment variables

```env
APP_ENV=development
APP_PORT=8080
APP_VERSION=1.0.0

DATABASE_URL=postgres://postgres:postgres@localhost:5432/cvforge?sslmode=disable

JWT_ACCESS_SECRET=access-secret
JWT_REFRESH_SECRET=refresh-secret
JWT_ACCESS_EXPIRES_IN=15m
JWT_REFRESH_EXPIRES_IN=7d

CORS_ALLOWED_ORIGINS=http://localhost:3000

AI_PROVIDER=openai
AI_API_KEY=
AI_MODEL=gpt-4o-mini
AI_TIMEOUT_SECONDS=30

AI_DAILY_REVIEW_LIMIT=3
```

---

## 21. Makefile commands

```makefile
run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./...

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down

sqlc:
	sqlc generate

seed:
	go run ./cmd/seed

docker-up:
	docker compose up -d

docker-down:
	docker compose down
```

---

## 22. Docker Compose MVP

```yaml
services:
  postgres:
    image: postgres:16
    container_name: cvforge-postgres
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: cvforge
    ports:
      - "5432:5432"
    volumes:
      - cvforge_pg_data:/var/lib/postgresql/data

volumes:
  cvforge_pg_data:
```

---

## 23. Development phases

### Phase 1 — Foundation

Output:

- Go project structure
- Config loader
- Postgres connection
- Health endpoint
- Docker compose
- Migration setup
- sqlc setup

Done when:

- `GET /api/v1/health` works
- Database connected
- Migration can run

### Phase 2 — Auth

Output:

- Register
- Login
- Refresh token
- Auth middleware
- Get me

Done when:

- User can register/login
- Protected route works

### Phase 3 — CV Core

Output:

- Create CV
- List CVs
- Get CV detail
- Update CV meta
- Delete CV
- Duplicate CV

Done when:

- User can manage multiple CVs
- Ownership works
- Duplicate uses transaction

### Phase 4 — CV Sections

Output:

- Profile
- Experience
- Education
- Skill
- Project
- Certificate

Done when:

- Frontend can build a full CV from API

### Phase 5 — Template + Public CV

Output:

- Template list
- Set template
- Set theme
- Publish CV
- Public CV endpoint

Done when:

- Anyone can view public CV by slug
- Private CV cannot be viewed publicly

### Phase 6 — AI Review

Output:

- Build CV snapshot
- Call AI provider
- Parse feedback JSON
- Save ai_review
- List review history

Done when:

- User can get CV score and feedback
- Review history is saved
- Quota works

### Phase 7 — Backend polish

Output:

- Better errors
- Request logging
- Unit tests
- Integration tests
- Graceful shutdown
- API docs

---

## 24. Testing checklist

### Auth

- Register success
- Register duplicate email
- Login success
- Login wrong password
- Refresh token success
- Refresh revoked/expired token

### CV

- Create CV
- List own CVs
- Cannot access another user's CV
- Update CV
- Delete CV
- Duplicate CV with all sections

### Public CV

- Public CV can be viewed
- Private CV returns 404
- Deleted CV returns 404

### AI Review

- Create review success
- Exceed daily quota
- AI provider failed
- Invalid JSON from AI
- Review stores snapshot

---

## 25. MVP acceptance criteria

MVP hoàn thành khi:

1. User có thể register/login.
2. User có thể tạo CV.
3. User có thể nhập đầy đủ profile, experience, education, skill, project, certificate.
4. User có thể chọn template và màu.
5. User có thể publish CV.
6. Guest có thể xem CV public bằng slug.
7. User có thể bấm AI Review và nhận score.
8. User có thể xem lịch sử AI review.
9. Backend chạy được bằng Docker Compose.
10. Database có migration và seed demo data.

---

## 26. Version nâng cấp sau MVP

### V1.1

- Async AI review job
- Polling review status
- Better AI retry
- AI rewrite từng section

### V1.2

- Export PDF
- Upload avatar
- Upload project thumbnail
- Public view analytics

### V1.3

- Subscription
- Payment
- More AI reviews for paid user
- Multiple language CV

### V1.4

- Import CV from JSON/Markdown
- Import LinkedIn profile
- Job description matching

---

## 27. Backend learning goals mapping

| Feature | Go/backend knowledge |
|---|---|
| Auth | JWT, bcrypt, middleware, context |
| CV CRUD | handler/service/repository |
| Postgres | SQL, migration, index, JSONB |
| sqlc | type-safe query |
| Ownership | authorization pattern |
| Duplicate CV | transaction |
| Public CV | optimized aggregate response |
| AI Review | external API integration |
| AI snapshot | JSONB audit trail |
| Quota | usage tracking |
| Docker | local dev environment |
| Testing | unit/integration test |

---

## 28. Thứ tự code khuyến nghị

Nên code theo thứ tự này:

1. Setup project + health check
2. Config + DB connection
3. Migration users/cvs/templates
4. Auth register/login/me
5. CV create/list/get/update/delete
6. CV profile
7. Experience
8. Skills
9. Projects
10. Education + certificates
11. Template/theme
12. Public CV endpoint
13. AI review mock response
14. AI review real provider
15. Seed data
16. Dockerfile + README
17. Test cơ bản

> Khuyến nghị: **AI review nên làm mock trước**, ví dụ backend trả điểm giả `78/100`, sau đó mới tích hợp provider thật. Như vậy bạn không bị kẹt vì API key trong lúc build core backend.
