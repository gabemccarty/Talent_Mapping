package csv

import (
	"encoding/csv"
	"strings"
)

// Row is one candidate from RocketReach-style CSV.
type Row struct {
	Name         string
	Title        string
	Company      string
	LinkedInURL  string
	Email        string
	RocketReach  string
}

// ParseRocketReach parses CSV text with header Name, Title, Company, LinkedIn URL, Email, RocketReach URL.
func ParseRocketReach(text string) ([]Row, error) {
	text = strings.TrimPrefix(text, "\ufeff")
	r := csv.NewReader(strings.NewReader(text))
	records, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) < 2 {
		return nil, nil
	}
	header := records[0]
	nameIdx, titleIdx, companyIdx, linkedInIdx, emailIdx, rrIdx := -1, -1, -1, -1, -1, -1
	for i, h := range header {
		h = strings.TrimSpace(strings.ToLower(h))
		switch h {
		case "name":
			nameIdx = i
		case "title":
			titleIdx = i
		case "company":
			companyIdx = i
		case "linkedin url", "linkedin url ":
			linkedInIdx = i
		case "email":
			emailIdx = i
		case "rocketreach url", "rocketreach url ":
			rrIdx = i
		}
	}
	var rows []Row
	for i := 1; i < len(records); i++ {
		rec := records[i]
		row := Row{}
		if nameIdx >= 0 && nameIdx < len(rec) {
			row.Name = strings.TrimSpace(rec[nameIdx])
		}
		if titleIdx >= 0 && titleIdx < len(rec) {
			row.Title = strings.TrimSpace(rec[titleIdx])
		}
		if companyIdx >= 0 && companyIdx < len(rec) {
			row.Company = strings.TrimSpace(rec[companyIdx])
		}
		if linkedInIdx >= 0 && linkedInIdx < len(rec) {
			row.LinkedInURL = strings.TrimSpace(rec[linkedInIdx])
		}
		if emailIdx >= 0 && emailIdx < len(rec) {
			row.Email = strings.TrimSpace(rec[emailIdx])
		}
		if rrIdx >= 0 && rrIdx < len(rec) {
			row.RocketReach = strings.TrimSpace(rec[rrIdx])
		}
		if row.Name == "" && row.LinkedInURL == "" {
			continue
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// LinkedInHandle extracts the LinkedIn slug from a URL (e.g. https://www.linkedin.com/in/john-doe -> john-doe).
func LinkedInHandle(url string) string {
	url = strings.TrimSpace(url)
	if url == "" {
		return ""
	}
	const in = "/in/"
	idx := strings.Index(strings.ToLower(url), in)
	if idx == -1 {
		return ""
	}
	slug := url[idx+len(in):]
	if end := strings.IndexAny(slug, "?#/"); end != -1 {
		slug = slug[:end]
	}
	return strings.Trim(slug, "/")
}
