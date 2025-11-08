package dto

import "mime/multipart"

type JobVacancyRequest struct {
	Picture       *multipart.FileHeader `form:"picture" json:"picture" binding:"required"`
	CompanyName   string                `form:"companyName" json:"companyName" binding:"required"`
	Location      string                `form:"location" json:"location" binding:"required"`
	Position      string                `form:"position" json:"position" binding:"required"`
	JobType       string                `form:"jobType" json:"jobType" binding:"required"`
	Description   string                `form:"description" json:"description" binding:"required"`
	Qualification []string              `form:"qualifications" json:"qualifications" binding:"required"`
	ClosedDate    string                `form:"closedDate" json:"closedDate" binding:"required"`
}

type JobVacancyPayload struct {
	ID            string `json:"id"`
	Picture       string `json:"picture"`
	CompanyName   string `json:"companyName"`
	Location      string `json:"location"`
	Position      string `json:"position"`
	JobType       string `json:"jobType"`
	Description   string `json:"description"`
	Qualification []string `json:"qualifications"`
	PublishedDate string `json:"publishedDate"`
	ClosedDate    string `json:"closedDate"`
}

type DataJobVacancy struct {
	Count int                `json:"count"`
	Data  []JobVacancyPayload `json:"data"`
}
