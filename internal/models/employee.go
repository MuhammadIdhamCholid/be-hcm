package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Employee struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	UserID           uuid.UUID  `gorm:"type:uuid;index" json:"userId,omitempty"`
	CompanyProfileID uuid.UUID  `gorm:"type:uuid;not null;index" json:"companyProfileId"`
	DepartmentID     *uuid.UUID `gorm:"type:uuid;index" json:"departmentId,omitempty"`
	RoleID           uuid.UUID  `gorm:"type:uuid;index" json:"roleId,omitempty"`

	// personal information
	FullName      string     `gorm:"size:150" json:"fullName"`
	BirthPlace    *string    `gorm:"size:255" json:"birthPlace"`
	BirthDate     *time.Time `json:"birthDate"`
	Gender        *string    `gorm:"size:50" json:"gender"`
	KTPNumber     *string    `gorm:"uniqueIndex:uni_ktp_company;size:50" json:"ktpNumber"`
	NPWPNumber    *string    `gorm:"uniqueIndex:uni_npwp_company;size:50" json:"npwpNumber"`
	MaritalStatus *string    `gorm:"size:50" json:"maritalStatus"`
	BPJSForHealth *string    `gorm:"size:50" json:"bpjsForHealth"`
	BPJSForWork   *string    `gorm:"size:50" json:"bpjsForWork"`

	// address data
	Address         *string `gorm:"size:255" json:"address"`
	PhoneNumber     *string `gorm:"size:50" json:"phoneNumber"`
	DomicileAddress *string `gorm:"size:255" json:"domicileAddress"`
	EmergencyPhone  *string `gorm:"size:50" json:"emergencyPhone"`
	User            *User   `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"user,omitempty"`

	// education data
	LastEducation       *string         `gorm:"size:255" json:"lastEducation"`
	EducationBackground *datatypes.JSON `gorm:"type:json" json:"educationBackground"`
	Certification       *datatypes.JSON `gorm:"type:json" json:"certification"`

	// work data
	IDCardNumber     *string      `gorm:"uniqueIndex:uni_idcard_company;size:50" json:"idCardNumber"`
	JoinedDate       *time.Time   `json:"joinedDate"`
	Department       *Department `gorm:"foreignKey:DepartmentID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"department,omitempty"`
	PKWTTNumber      *string      `gorm:"uniqueIndex:uni_pkwtt_company;size:50" json:"pkwttNumber"`
	EmploymentStatus string      `gorm:"size:50" json:"employmentStatus"`
	ResignDate       *time.Time  `json:"resignDate"`
	Status           string      `gorm:"size:50" json:"status"`

	// health data
	BloodType     *string `gorm:"size:50" json:"bloodType"`
	HealthStatus  *string `gorm:"size:50" json:"healthStatus"`
	MedicalRecord *string `gorm:"size:255" json:"medicalRecord"`

	// administrative data
	BankAccountNumber *string  `gorm:"size:50" json:"bankAccountNumber"`
	TotalIncome       *float64 `json:"totalIncome"`

	// information data
	Picture        *string         `gorm:"size:255" json:"picture"`
	Role           *Role           `gorm:"foreignKey:RoleID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"role,omitempty"`
	CompanyProfile *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	Attendances    []Attendance    `gorm:"foreignKey:EmployeeID" json:"attendances,omitempty"`
	WorkLeaves     []WorkLeave     `gorm:"foreignKey:EmployeeID" json:"workLeaves,omitempty"`
	EmployeeShifts []EmployeeShift `gorm:"foreignKey:EmployeeID" json:"employeeShifts,omitempty"`
	WorkPlans      []WorkPlan      `gorm:"foreignKey:CreatedByID" json:"workPlans,omitempty"`
}
