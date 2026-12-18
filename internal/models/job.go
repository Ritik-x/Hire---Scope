package models

import "time"

type Job struct {
	ID             int64      `json:"id"`
    ExternalID     string     `json:"external_id"`
    Source         string     `json:"source"`
    Company        string     `json:"company"`
    Title          string     `json:"title"`
    Location       string     `json:"location"`
    Description    string     `json:"description"`
    JobURL         string     `json:"job_url"`
    EmploymentType string     `json:"employment_type"`
    ExperienceLevel string    `json:"experience_level"`
    PostedAt       *time.Time `json:"posted_at"`
    FirstSeenAt    time.Time  `json:"first_seen_at"`
    LastSeenAt     time.Time  `json:"last_seen_at"`
    Status         string     `json:"status"`
    CreatedAt      time.Time  `json:"created_at"`
    UpdatedAt      time.Time  `json:"updated_at"`
}