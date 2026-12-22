package application

import (
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	StatusSaved     = "saved"
	StatusApplied   = "applied"
	StatusInterview = "interview"
	StatusOffer     = "offer"
	StatusRejected  = "rejected"
)

// ValidStatuses lists the statuses accepted by the API, in lifecycle order.
var ValidStatuses = []string{
	StatusSaved,
	StatusApplied,
	StatusInterview,
	StatusOffer,
	StatusRejected,
}

// Application is a job application tracked by the API.
type Application struct {
	ID        int64     `json:"id"`
	Company   string    `json:"company"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	URL       string    `json:"url"`
	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ApplicationInput is the payload accepted by POST and PUT /applications.
type ApplicationInput struct {
	Company string `json:"company"`
	Role    string `json:"role"`
	Status  string `json:"status"`
	URL     string `json:"url"`
	Notes   string `json:"notes"`
}

func IsValidStatus(status string) bool {
	for _, s := range ValidStatuses {
		if s == status {
			return true
		}
	}
	return false
}

// Normalize trims whitespace and applies defaults. It should be called before Validate.
func (in *ApplicationInput) Normalize() {
	in.Company = strings.TrimSpace(in.Company)
	in.Role = strings.TrimSpace(in.Role)
	in.URL = strings.TrimSpace(in.URL)
	in.Notes = strings.TrimSpace(in.Notes)
	in.Status = strings.ToLower(strings.TrimSpace(in.Status))
	if in.Status == "" {
		in.Status = StatusSaved
	}
}

// Validate returns a map of field -> message. An empty map means the input is valid.
func (in ApplicationInput) Validate() map[string]string {
	fields := make(map[string]string)

	if in.Company == "" {
		fields["company"] = "is required"
	} else if utf8.RuneCountInString(in.Company) > 120 {
		fields["company"] = "must be at most 120 characters"
	}

	if in.Role == "" {
		fields["role"] = "is required"
	} else if utf8.RuneCountInString(in.Role) > 120 {
		fields["role"] = "must be at most 120 characters"
	}

	if !IsValidStatus(in.Status) {
		fields["status"] = "must be one of: saved, applied, interview, offer, rejected"
	}

	if in.URL != "" {
		u, err := url.ParseRequestURI(in.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			fields["url"] = "must be a valid http(s) URL"
		} else if utf8.RuneCountInString(in.URL) > 500 {
			fields["url"] = "must be at most 500 characters"
		}
	}

	if utf8.RuneCountInString(in.Notes) > 2000 {
		fields["notes"] = "must be at most 2000 characters"
	}

	return fields
}
