package gem

// Project is a Gem project (from list/create).
type Project struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	UserID      string `json:"user_id"`
	PrivacyType string `json:"privacy_type"`
	Description string `json:"description"`
	IsArchived  bool   `json:"is_archived"`
}

// CreateProjectRequest is the body for POST /v0/projects.
type CreateProjectRequest struct {
	UserID      string `json:"user_id"`
	Name        string `json:"name"`
	PrivacyType string `json:"privacy_type,omitempty"`
	Description string `json:"description,omitempty"`
}

// User is a Gem team user (for project ownership).
type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// CreateCandidateRequest matches Gem API POST /v0/candidates.
type CreateCandidateRequest struct {
	FirstName      string   `json:"first_name,omitempty"`
	LastName       string   `json:"last_name,omitempty"`
	LinkedInHandle string   `json:"linked_in_handle,omitempty"`
	Title          string   `json:"title,omitempty"`
	Company        string   `json:"company,omitempty"`
	Location       string   `json:"location,omitempty"`
	ProjectIDs     []string `json:"project_ids,omitempty"`
	Autofill       bool     `json:"autofill,omitempty"`
	CreatedBy      string   `json:"created_by,omitempty"`
}

// Candidate is the Gem API candidate object (subset we use).
type Candidate struct {
	ID             string   `json:"id"`
	FirstName      string   `json:"first_name"`
	LastName       string   `json:"last_name"`
	Title          string   `json:"title"`
	Company        string   `json:"company"`
	Location       string   `json:"location"`
	LinkedInHandle string   `json:"linked_in_handle"`
	Emails         []Email  `json:"emails,omitempty"`
	Profiles       []Profile `json:"profiles,omitempty"`
}

type Email struct {
	EmailAddress string `json:"email_address"`
	IsPrimary   bool   `json:"is_primary"`
}

type Profile struct {
	Network string `json:"network"`
	URL     string `json:"url"`
}

// ProjectMembership is from GET /v0/projects/{id}/candidates.
type ProjectMembership struct {
	CandidateID string `json:"candidate_id"`
	AddedAt     int64  `json:"added_at"`
}
