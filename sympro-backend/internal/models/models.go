package models

import "time"

type User struct {
	ID       string `bson:"userId"`
	Email    string `bson:"email"`
	Password string `bson:"password"`
}

type Project struct {
	ProjectID  string                 `bson:"projectId"`
	Name       string                 `bson:"name"`
	Description string                `bson:"description"`
	LLMProvider string                `bson:"llmProvider"`
	LLMKeyEnc   string                `bson:"llmApiKey"`
	Protocol    map[string]interface{} `bson:"protocol"`
	TotalStudies int                  `bson:"totalStudies"`
	CreatedAt   time.Time             `bson:"createdAt"`
}

type Study struct {
	StudyID     string      `bson:"studyId"`
	ProjectID   string      `bson:"projectId"`
	ID          string      `bson:"ID"`
	Title       string      `bson:"title"`
	Author      string      `bson:"author"`
	Year        int         `bson:"year"`
	Journal     string      `bson:"journal"`
	Abstract    string      `bson:"abstract"`
	ArticleType string      `bson:"article_type"`
	Decision    string      `bson:"decision"`
	AISuggestion string     `bson:"aiSuggestion,omitempty"`
	AIConfidence float64    `bson:"aiConfidence,omitempty"`
	AIReason    string      `bson:"aiReason,omitempty"`
	AIResponse  interface{} `bson:"aiJsonResponse,omitempty"`
	DecidedAt   *time.Time  `bson:"decidedAt,omitempty"`
}
