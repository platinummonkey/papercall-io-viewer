package main

import "time"

type Submission struct {
	Name           string    `json:"name"`
	Email          string    `json:"email"`
	Avatar         string    `json:"avatar"`
	Location       string    `json:"location"`
	Bio            string    `json:"bio"`
	Twitter        string    `json:"twitter"`
	URL            string    `json:"url"`
	Organization   string    `json:"organization"`
	ShirtSize      string    `json:"shirt_size"`
	TalkFormat     string    `json:"talk_format"`
	Title          string    `json:"title"`
	Abstract       string    `json:"abstract"`
	Description    string    `json:"description"`
	Notes          string    `json:"notes"`
	AudienceLevel  string    `json:"audience_level"`
	Tags           []string  `json:"tags"`
	Rating         float64   `json:"rating"`
	State          string    `json:"state"`
	Confirmed      bool      `json:"confirmed"`
	CreatedAt      time.Time `json:"created_at"`
	AdditionalInfo *string   `json:"additional_info"`
}

type UserData struct {
	FilePath string            `json:"file_path"`
	Reviews  map[string]Review `json:"reviews"`
}

type Review struct {
	Rating int    `json:"rating"`
	Notes  string `json:"notes"`
}

func (s *Submission) GetID() string {
	return s.Email + "_" + s.Title
}