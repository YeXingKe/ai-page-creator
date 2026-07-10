package models

import "gorm.io/gorm"

// Page represents an AI-generated page stored in the database.
type Page struct {
	gorm.Model
	Title   string `gorm:"not null" json:"title"`
	Slug    string `gorm:"uniqueIndex;not null" json:"slug"`
	Content string `gorm:"type:text" json:"content"`
	Prompt  string `gorm:"type:text" json:"prompt"`
}
