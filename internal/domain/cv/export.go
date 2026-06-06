package cv

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	"github.com/cps/cvforge/internal/domain/apperr"
)

const (
	exportArchiveName = "cvs-export.zip"
	exportContentType = "application/zip"
	maxPDFLineLen     = 92
)

var filenameUnsafe = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func (s *service) ExportPDFs(ctx context.Context, userID uuid.UUID, input ExportPDFRequest) (ExportFile, error) {
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	usedNames := map[string]int{}

	for _, cvID := range input.CVIDs {
		full, err := s.GetFull(ctx, userID, cvID)
		if err != nil {
			_ = zw.Close()
			return ExportFile{}, err
		}
		pdf, err := renderCVPDF(full)
		if err != nil {
			_ = zw.Close()
			return ExportFile{}, apperr.Internal(err)
		}
		entry, err := zw.Create(uniquePDFName(full.CV, usedNames))
		if err != nil {
			_ = zw.Close()
			return ExportFile{}, apperr.Internal(err)
		}
		if _, err := entry.Write(pdf); err != nil {
			_ = zw.Close()
			return ExportFile{}, apperr.Internal(err)
		}
	}
	if err := zw.Close(); err != nil {
		return ExportFile{}, apperr.Internal(err)
	}
	return ExportFile{Filename: exportArchiveName, ContentType: exportContentType, Data: archive.Bytes()}, nil
}

func renderCVPDF(full FullCV) ([]byte, error) {
	lines := cvPDFLines(full)
	pages := paginateLines(lines, 44)
	return writeSimplePDF(pages), nil
}

func cvPDFLines(full FullCV) []string {
	var lines []string
	profile := full.Profile
	title := full.CV.Title
	if profile != nil && profile.FullName != nil && strings.TrimSpace(*profile.FullName) != "" {
		title = *profile.FullName
	}
	lines = append(lines, title)
	if profile != nil {
		if profile.Headline != nil {
			lines = appendWrapped(lines, *profile.Headline)
		}
		contacts := compactStrings(ptrValue(profile.Email), ptrValue(profile.Phone), ptrValue(profile.Location), ptrValue(profile.LinkedInURL), ptrValue(profile.GitHubURL), ptrValue(profile.PortfolioURL))
		if len(contacts) > 0 {
			lines = appendWrapped(lines, strings.Join(contacts, " | "))
		}
		if profile.Summary != nil && strings.TrimSpace(*profile.Summary) != "" {
			lines = appendSection(lines, "Summary")
			lines = appendWrapped(lines, *profile.Summary)
		}
	}

	if len(full.Experiences) > 0 {
		lines = appendSection(lines, "Experience")
		for _, item := range full.Experiences {
			lines = appendWrapped(lines, item.Position+" - "+item.Company+dateRange(item.StartDate, item.EndDate, item.IsCurrent))
			if item.Description != nil {
				lines = appendWrapped(lines, *item.Description)
			}
			lines = appendBullets(lines, rawList(item.Achievements))
			tech := rawList(item.TechStack)
			if len(tech) > 0 {
				lines = appendWrapped(lines, "Tech: "+strings.Join(tech, ", "))
			}
		}
	}

	if len(full.Projects) > 0 {
		lines = appendSection(lines, "Projects")
		for _, item := range full.Projects {
			lines = appendWrapped(lines, item.Name)
			if item.Description != nil {
				lines = appendWrapped(lines, *item.Description)
			}
			lines = appendBullets(lines, rawList(item.Highlights))
			tech := rawList(item.TechStack)
			if len(tech) > 0 {
				lines = appendWrapped(lines, "Tech: "+strings.Join(tech, ", "))
			}
		}
	}

	if len(full.Skills) > 0 {
		lines = appendSection(lines, "Skills")
		var skills []string
		for _, item := range full.Skills {
			label := item.Name
			if item.Level != nil && *item.Level != "" {
				label += " (" + *item.Level + ")"
			}
			skills = append(skills, label)
		}
		lines = appendWrapped(lines, strings.Join(skills, ", "))
	}

	if len(full.Educations) > 0 {
		lines = appendSection(lines, "Education")
		for _, item := range full.Educations {
			parts := compactStrings(item.School, ptrValue(item.Degree), ptrValue(item.FieldOfStudy))
			lines = appendWrapped(lines, strings.Join(parts, " - ")+dateRange(item.StartDate, item.EndDate, false))
			if item.Description != nil {
				lines = appendWrapped(lines, *item.Description)
			}
		}
	}

	if len(full.Certificates) > 0 {
		lines = appendSection(lines, "Certificates")
		for _, item := range full.Certificates {
			label := item.Name
			if item.Issuer != nil && *item.Issuer != "" {
				label += " - " + *item.Issuer
			}
			if item.IssuedDate != nil {
				label += " (" + formatMonth(item.IssuedDate) + ")"
			}
			lines = appendWrapped(lines, label)
		}
	}

	return lines
}

func appendSection(lines []string, title string) []string {
	return append(lines, "", strings.ToUpper(title))
}

func appendBullets(lines []string, items []string) []string {
	for _, item := range items {
		lines = appendWrapped(lines, "- "+item)
	}
	return lines
}

func appendWrapped(lines []string, value string) []string {
	for _, paragraph := range strings.Split(value, "\n") {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph == "" {
			continue
		}
		for len(paragraph) > maxPDFLineLen {
			cut := strings.LastIndex(paragraph[:maxPDFLineLen], " ")
			if cut < 30 {
				cut = maxPDFLineLen
			}
			lines = append(lines, strings.TrimSpace(paragraph[:cut]))
			paragraph = strings.TrimSpace(paragraph[cut:])
		}
		lines = append(lines, paragraph)
	}
	return lines
}

func paginateLines(lines []string, limit int) [][]string {
	if len(lines) == 0 {
		return [][]string{{"CV"}}
	}
	var pages [][]string
	for len(lines) > 0 {
		end := limit
		if len(lines) < end {
			end = len(lines)
		}
		pages = append(pages, lines[:end])
		lines = lines[end:]
	}
	return pages
}

func writeSimplePDF(pages [][]string) []byte {
	var body bytes.Buffer
	offsets := []int{0}
	writeObj := func(id int, content string) {
		offsets = append(offsets, body.Len())
		fmt.Fprintf(&body, "%d 0 obj\n%s\nendobj\n", id, content)
	}

	pageIDs := make([]int, len(pages))
	contentIDs := make([]int, len(pages))
	for i := range pages {
		pageIDs[i] = 4 + i*2
		contentIDs[i] = pageIDs[i] + 1
	}

	writeObj(1, "<< /Type /Catalog /Pages 2 0 R >>")
	var kids strings.Builder
	for _, id := range pageIDs {
		fmt.Fprintf(&kids, "%d 0 R ", id)
	}
	writeObj(2, fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids.String(), len(pageIDs)))
	writeObj(3, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")

	for i, lines := range pages {
		content := pageContent(lines)
		writeObj(pageIDs[i], fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 3 0 R >> >> /Contents %d 0 R >>", contentIDs[i]))
		writeObj(contentIDs[i], fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content))
	}

	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n")
	bodyStart := out.Len()
	out.Write(body.Bytes())
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n", len(offsets))
	out.WriteString("0000000000 65535 f \n")
	for i := 1; i < len(offsets); i++ {
		fmt.Fprintf(&out, "%010d 00000 n \n", bodyStart+offsets[i])
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xref)
	return out.Bytes()
}

func pageContent(lines []string) string {
	var b strings.Builder
	b.WriteString("BT\n/F1 12 Tf\n50 750 Td\n16 TL\n")
	for i, line := range lines {
		if i == 0 {
			b.WriteString("/F1 20 Tf\n")
		} else if line == strings.ToUpper(line) && line != "" && !strings.HasPrefix(line, "-") {
			b.WriteString("/F1 14 Tf\n")
		} else {
			b.WriteString("/F1 12 Tf\n")
		}
		fmt.Fprintf(&b, "(%s) Tj\nT*\n", escapePDFText(line))
	}
	b.WriteString("ET")
	return b.String()
}

func escapePDFText(value string) string {
	var b strings.Builder
	for _, r := range value {
		if r == '\\' || r == '(' || r == ')' {
			b.WriteByte('\\')
			b.WriteRune(r)
			continue
		}
		if r > unicode.MaxASCII {
			b.WriteByte('?')
			continue
		}
		if r == '\t' {
			b.WriteByte(' ')
			continue
		}
		if r >= 32 || r == '\n' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func rawList(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}
	var values []interface{}
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil
	}
	out := make([]string, 0, len(values))
	for _, value := range values {
		text := strings.TrimSpace(fmt.Sprint(value))
		if text != "" {
			out = append(out, text)
		}
	}
	return out
}

func ptrValue(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func compactStrings(values ...string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			out = append(out, strings.TrimSpace(value))
		}
	}
	return out
}

func dateRange(start *time.Time, end *time.Time, current bool) string {
	if start == nil && end == nil && !current {
		return ""
	}
	from := ""
	if start != nil {
		from = formatMonth(start)
	}
	to := "Present"
	if !current {
		to = ""
		if end != nil {
			to = formatMonth(end)
		}
	}
	if from == "" && to == "" {
		return ""
	}
	return " (" + strings.Trim(strings.TrimSpace(from+" - "+to), "-") + ")"
}

func formatMonth(value *time.Time) string {
	return value.Format("2006-01")
}

func uniquePDFName(meta CV, used map[string]int) string {
	base := strings.TrimSpace(meta.Slug)
	if base == "" {
		base = strings.TrimSpace(meta.Title)
	}
	base = strings.Trim(filenameUnsafe.ReplaceAllString(base, "-"), "-._")
	if base == "" {
		base = "cv-" + meta.ID.String()
	}
	count := used[base] + 1
	used[base] = count
	if count > 1 {
		base += "-" + strconv.Itoa(count)
	}
	return base + ".pdf"
}
