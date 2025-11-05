package mocks

import (
	"errors"
	"time"

	"hcmosi-backend/internal/dto"

	"github.com/google/uuid"
)

type MockCompanyService struct {
	Companies  map[uuid.UUID]dto.CompanyProfileResponse
	Logs       []string
	ForceError error
}

func NewMockCompanyService() *MockCompanyService {
	return &MockCompanyService{
		Companies: make(map[uuid.UUID]dto.CompanyProfileResponse),
		Logs:      []string{},
	}
}

// LogAction mock
func (m *MockCompanyService) LogAction(userID, companyID uuid.UUID, action string) error {
	if m.ForceError != nil {
		return m.ForceError
	}
	m.Logs = append(m.Logs, action)
	return nil
}

// UpdateCompany mock
func (m *MockCompanyService) UpdateCompany(userID, companyID uuid.UUID, req dto.UpdateCompanyProfileRequest) (*dto.CompanyProfileResponse, error) {
	if m.ForceError != nil {
		return nil, m.ForceError
	}

	// cek apakah company ada
	company, ok := m.Companies[companyID]
	if !ok {
		return nil, errors.New("company not found")
	}

	// patch field
	if req.Name != nil {
		company.Name = *req.Name
	}
	// if req.Address != nil {
	// 	company.Address = *req.Address
	// }
	if req.PhoneNumber != nil {
		company.PhoneNumber = *req.PhoneNumber
	}
	if req.EmailAddress != nil {
		company.EmailAddress = req.EmailAddress
	}
	if req.Website != nil {
		company.Website = req.Website
	}
	if req.NPWP != nil {
		company.NPWP = req.NPWP
	}
	if req.BusinessPermit != nil {
		company.BusinessPermit = req.BusinessPermit
	}
	if req.Industry != nil {
		company.Industry = req.Industry
	}
	if req.BusinessCategory != nil {
		company.BusinessCategory = req.BusinessCategory
	}
	if req.FoundedYear != nil {
		company.FoundedYear = req.FoundedYear
	}
	if req.BusinessType != nil {
		company.BusinessType = req.BusinessType
	}
	if req.EmployeeCount != nil {
		company.EmployeeCount = req.EmployeeCount
	}
	if req.AnnualRevenue != nil {
		company.AnnualRevenue = req.AnnualRevenue
	}
	if req.PrimaryContact != nil {
		company.PrimaryContact = req.PrimaryContact
	}
	if req.SocialMedia != nil {
		company.SocialMedia = *req.SocialMedia
	}
	if req.CustomerStatus != nil {
		company.CustomerStatus = req.CustomerStatus
	}
	if req.CommunicationPref != nil {
		company.CommunicationPref = req.CommunicationPref
	}
	if req.Keywords != nil {
		company.Keywords = req.Keywords
	}
	if req.RegionCode != nil {
		company.RegionCode = req.RegionCode
	}
	if req.DataSource != nil {
		company.DataSource = req.DataSource
	}
	if req.DataOwner != nil {
		company.DataOwner = req.DataOwner
	}
	if req.Notes != nil {
		company.Notes = req.Notes
	}
	if req.IsActive != nil {
		company.IsActive = *req.IsActive
	}
	if req.Picture != nil {
		company.Picture = req.Picture
	}

	company.UpdatedAt = time.Now()
	m.Companies[companyID] = company

	return &company, nil
}
