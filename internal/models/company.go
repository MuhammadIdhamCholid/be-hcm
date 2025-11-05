package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Company struct {
	ID                uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Name              string         `gorm:"type:varchar(255);not null" json:"name"`
	NPWP              *string        `gorm:"type:varchar(20);uniqueIndex" json:"npwp"`
	PhoneNumber       string         `gorm:"type:varchar(50);index;not null" json:"phoneNumber"`
	EmailAddress      *string        `gorm:"type:varchar(100)" json:"emailAddress"`
	Website           *string        `gorm:"type:varchar(255)" json:"website"`
	Address           string         `gorm:"type:text" json:"address"`
	Industry          *string        `gorm:"type:varchar(100)" json:"industry"`
	BusinessCategory  *string        `gorm:"type:varchar(100)" json:"businessCategory"`
	BusinessPermit    *string        `gorm:"type:varchar(20)" json:"businessPermit"`
	BusinessType      *string        `gorm:"type:varchar(50)" json:"businessType"`
	FoundedYear       *int           `gorm:"type:int" json:"foundedYear"`
	EmployeeCount     *int           `gorm:"type:int" json:"employeeCount"`
	AnnualRevenue     *float64       `gorm:"type:numeric" json:"annualRevenue"`
	PrimaryContact    *string        `gorm:"type:varchar(100)" json:"primaryContact"`
	SocialMedia       datatypes.JSON `gorm:"type:jsonb" json:"socialMedia"`
	CustomerStatus    *string        `gorm:"type:varchar(50)" json:"customerStatus"`
	CommunicationPref *string        `gorm:"type:varchar(50)" json:"communicationPreference"`
	RegionCode        *string        `gorm:"type:varchar(50);index" json:"regionCode"`
	DataSource        *string        `gorm:"type:varchar(100)" json:"dataSource"`
	DataOwner         *string        `gorm:"type:varchar(100)" json:"dataOwner"`
	Keywords          *string        `gorm:"type:text" json:"keywords"`
	Notes             *string        `gorm:"type:text" json:"notes"`
	IsActive          bool           `gorm:"type:boolean;default:true" json:"isActive"`
	Shifts            []CompanyShift `gorm:"foreignKey:CompanyID" json:"shifts"`
	Picture           *string        `gorm:"type:varchar(255)" json:"picture"`
	
	OfficeLatitude    *float64        `json:"officeLatitude"`
	OfficeLongitude   *float64        `json:"officeLongitude"`
	RadiusMeters      int            `gorm:"default:100" json:"radiusMeters"`

	CreatedAt         time.Time      `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt         time.Time      `gorm:"autoUpdateTime" json:"updatedAt"`
}

type CompanyShift struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyID uuid.UUID `gorm:"type:uuid;not null;index" json:"companyId"`

	Name      string `gorm:"type:varchar(100);not null" json:"name"`    // contoh: "Shift 1", "Shift 2"
	StartTime string `gorm:"type:varchar(5);not null" json:"startTime"` // simpan "08:00"
	EndTime   string `gorm:"type:varchar(5);not null" json:"endTime"`   // simpan "17:00"

	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}
