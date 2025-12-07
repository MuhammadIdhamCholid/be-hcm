package dto

import (
	"mime/multipart"
	"time"
)

type UpdateEmployeeProfileRequest struct {
	// === INFORMASI PRIBADI ===
	Picture         *multipart.FileHeader `form:"picture" json:"picture"` // file upload
	FullName        *string               `form:"fullName" json:"fullName"`
	BirthPlace      *string               `form:"birthPlace" json:"birthPlace"`
	BirthDate       *time.Time            `form:"birthDate" json:"birthDate"` // format: yyyy-mm-dd
	Gender          *string               `form:"gender" json:"gender"`
	KTPNumber       *string               `form:"ktpNumber" json:"ktpNumber"`
	NPWPNumber      *string               `form:"npwpNumber" json:"npwpNumber"`
	MaritalStatus   *string               `form:"maritalStatus" json:"maritalStatus"`
	Citizenship     *string               `form:"citizenship" json:"citizenship"`
	Religion        *string               `form:"religion" json:"religion"`
	Address         *string               `form:"address" json:"address"`
	DomicileAddress *string               `form:"domicileAddress" json:"domicileAddress"`
	BloodType       *string               `form:"bloodType" json:"bloodType"`

	// === INFORMASI KONTAK ===
	PhoneNumber    *string `form:"phoneNumber" json:"phoneNumber"`
	EmergencyPhone *string `form:"emergencyPhone" json:"emergencyPhone"`

	// === DATA PENDIDIKAN DAN SERTIFIKASI ===
	LastEducation      *string `form:"lastEducation" json:"lastEducation"`
	EducationInstitute *string `form:"educationInstitute" json:"educationInstitute"`
	Major              *string `form:"major" json:"major"`
	GraduationYear     *string `form:"graduationYear" json:"graduationYear"`
	CertificationJSON  *string `form:"certification" json:"certification"` // kirim JSON string dari frontend

	// === DATA KELUARGA ===
	SpouseName   *string `form:"spouseName" json:"spouseName"`
	ChildrenJSON *string `form:"children" json:"children"` // kirim JSON string dari frontend

	// === DATA KESEHATAN ===
	BPJSForHealth    *string    `form:"bpjsForHealth" json:"bpjsForHealth"`
	BPJSForWork      *string    `form:"bpjsForWork" json:"bpjsForWork"`
	Height           *string    `form:"height" json:"height"`
	Weight           *string    `form:"weight" json:"weight"`
	DiseaseHistory   *string    `form:"diseaseHistory" json:"diseaseHistory"`
	LastMedicalCheck *time.Time `form:"lastMedicalCheck" json:"lastMedicalCheck"`

	// === DATA ADMINISTRASI DAN PAYROLL ===
	BankAccountNumber *string  `form:"bankAccountNumber" json:"bankAccountNumber"`
	BankName          *string  `form:"bankName" json:"bankName"`
	BankAccountName   *string  `form:"bankAccountName" json:"bankAccountName"`
	TaxStatus         *string  `form:"taxStatus" json:"taxStatus"`
	BasicSalary       *float64 `form:"basicSalary" json:"basicSalary"`
	Allowances        *float64 `form:"allowances" json:"allowances"`
	TotalIncome       *float64 `form:"totalIncome" json:"totalIncome"`
}

type EmployeeProfileResponse struct {
	ID string `json:"id"`

	// === INFORMASI PRIBADI ===
	Picture         string `json:"picture"`
	FullName        string `json:"fullName"`
	BirthPlace      string `json:"birthPlace"`
	BirthDate       string `json:"birthDate"`
	Gender          string `json:"gender"`
	KTPNumber       string `json:"ktpNumber"`
	NPWPNumber      string `json:"npwpNumber"`
	MaritalStatus   string `json:"maritalStatus"`
	Citizenship     string `json:"citizenship"`
	Religion        string `json:"religion"`
	Address         string `json:"address"`
	DomicileAddress string `json:"domicileAddress"`
	BloodType       string `json:"bloodType"`

	// === DATA PEKERJAAN ===
	IDCardNumber     string             `json:"idCardNumber"`
	JoinedDate       string             `json:"joinedDate"`
	EmploymentStatus string             `json:"employmentStatus"`
	ResignDate       string             `json:"resignDate"`
	Status           string             `json:"status"`
	Role             RolePermissionPayload `json:"role,omitempty"`
	Department       DepartmentPayload  `json:"department,omitempty"`
	Shift            ShiftInfo   `json:"shift,omitempty"`

	// === INFORMASI KONTAK ===
	PhoneNumber    string `json:"phoneNumber"`
	EmergencyPhone string `json:"emergencyPhone"`

	// === DATA PENDIDIKAN DAN SERTIFIKASI ===
	LastEducation      string          `json:"lastEducation"`
	EducationInstitute string          `json:"educationInstitute"`
	Major              string          `json:"major"`
	GraduationYear     string          `json:"graduationYear"`
	Certification      []Certification `json:"certification"`

	// === DATA KELUARGA ===
	SpouseName string     `json:"spouseName"`
	Children   []Children `json:"children"`

	// === DATA KESEHATAN ===
	BPJSForHealth    string `json:"bpjsForHealth"`
	BPJSForWork      string `json:"bpjsForWork"`
	Height           string `json:"height"`
	Weight           string `json:"weight"`
	DiseaseHistory   string `json:"diseaseHistory"`
	LastMedicalCheck string `json:"lastMedicalCheck"`

	// === DATA ADMINISTRASI DAN PAYROLL ===
	BankAccountNumber string  `json:"bankAccountNumber"`
	BankName          string  `json:"bankName"`
	BankAccountName   string  `json:"bankAccountName"`
	TaxStatus         string  `json:"taxStatus"`
	BasicSalary       float64 `json:"basicSalary"`
	Allowances        float64 `json:"allowances"`
	TotalIncome       float64 `json:"totalIncome"`
}
