package models

import (
	"time"

	"github.com/google/uuid"
)

type JobVacancy struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	CompanyProfileID uuid.UUID  `gorm:"type:uuid;not null;index" json:"companyProfileId"`
	CreatedByID      uuid.UUID  `gorm:"type:uuid;index" json:"createdById,omitempty"`
	UpdatedByID      *uuid.UUID `gorm:"type:uuid;index" json:"updatedById,omitempty"`

	CompanyProfile *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`
	CreatedBy      *Employee       `gorm:"foreignKey:CreatedByID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"createdBy,omitempty"`
	UpdatedBy      *Employee       `gorm:"foreignKey:UpdatedByID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"updatedBy,omitempty"`

	Picture       string `json:"picture,omitempty"`
	CompanyName   string `gorm:"type:varchar(255);not null" json:"companyName"`
	Location      string `gorm:"type:varchar(255);not null" json:"location"`
	Position      string `gorm:"type:varchar(255);not null" json:"position"`
	JobType       string `gorm:"type:varchar(100);not null" json:"jobType"` // e.g. full-time, part-time
	Description   string `gorm:"type:text;not null" json:"description"`
	Qualification string `gorm:"type:text;not null" json:"qualification"`

	PublishedDate time.Time  `gorm:"not null" json:"publishedDate"`
	ClosedDate    *time.Time `json:"closedDate,omitempty"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	Applicants []Applicant `gorm:"foreignKey:JobVacancyID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"applicants,omitempty"`
}
