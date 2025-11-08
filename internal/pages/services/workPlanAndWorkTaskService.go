package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"humadify/internal/dto"
	"humadify/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WorkPlanAndWorkTaskServiceInterface interface {
	LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error
	CreateWorkPlan(userID, employeeID, companyProfileID uuid.UUID, req dto.WorkPlanRequest, ipAddress string) (*dto.WorkPlanPayload, error)
	DeleteWorkPlan(userID, employeeID, companyProfileID, workPlanID uuid.UUID, ipAddress string) error
	UpdateWorkPlan(userID, employeeID, companyProfileID, workPlanID uuid.UUID, req dto.WorkPlanRequest, ipAddress string) (*dto.WorkPlanPayload, error)

	DataWorkPlan(ctx context.Context, userID, companyProfileID uuid.UUID) (*dto.DataWorkPlan, error)
	DetailWorkPlan(ctx context.Context, userID, companyProfileID, workPlanID uuid.UUID) (*dto.WorkPlanPayload, error)

	// task
	CreateWorkTask(userID, employeeID, companyProfileID, workPlanID uuid.UUID, req dto.WorkTaskRequest, ipAddress string) (*dto.WorkTaskPayload, error)
	UpdateWorkTask(userID, employeID, companyProfileID, workPlanID, taskID uuid.UUID, req dto.WorkTaskRequest, ipAddress string) (*dto.WorkTaskPayload, error)
	DeleteWorkTask(userID, companyProfileID, workPlanID, taskID uuid.UUID, ipAddress string) error
	DataWorkTask(ctx context.Context, userID, companyProfileID, workPlanID uuid.UUID) (*dto.DataWorkTask, error)
	DetailWorkTask(ctx context.Context, userID, companyProfileID, workPlanID, taskID uuid.UUID) (*dto.WorkTaskPayload, error)
}

type WorkPlanAndWorkTaskService struct {
	DB *gorm.DB
}

func NewWorkPlanAndWorkTaskService(db *gorm.DB) WorkPlanAndWorkTaskServiceInterface {
	return &WorkPlanAndWorkTaskService{
		DB: db,
	}
}

func (s *WorkPlanAndWorkTaskService) LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error {
	var employee models.Employee
	var employeeName string

	if err := tx.First(&employee, "user_id = ?", userID).Error; err == nil {
		employeeName = employee.FullName
	} else {
		employeeName = "New User"
	}

	logEntry := models.LogAction{
		ID:               uuid.New(),
		UserID:           &userID,
		CompanyProfileID: &companyProfileID,
		Action:           fmt.Sprintf("%s by %s", action, employeeName),
		IPAddress:        ipAddress,
		DateTime:         time.Now(),
	}

	if err := tx.Create(&logEntry).Error; err != nil {
		return fmt.Errorf("failed to create log entry: %w", err)
	}

	return nil
}

func (s *WorkPlanAndWorkTaskService) CreateWorkPlan(userID, employeeID, companyProfileID uuid.UUID, req dto.WorkPlanRequest, ipAddress string) (*dto.WorkPlanPayload, error) {

	var resp *dto.WorkPlanPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var employee models.Employee
		if err := tx.
			Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found for user ID %s", userID)
		}

		layout := "2006-01-02"
		startDate, err := time.Parse(layout, req.StartDate)
		if err != nil {
			return fmt.Errorf("invalid start date format, must be YYYY-MM-DD")
		}
		endDate, err := time.Parse(layout, req.EndDate)
		if err != nil {
			return fmt.Errorf("invalid end date format, must be YYYY-MM-DD")
		}

		status := req.Status
		if status == "" {
			status = "To Do"
		}

		workPlan := models.WorkPlan{
			ID:               uuid.New(),
			CompanyProfileID: companyProfileID,
			CreatedByID:      employee.ID,
			Name:             req.Name,
			Description:      req.Description,
			StartDate:        &startDate,
			EndDate:          &endDate,
			Status:           status,
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		}

		if len(req.Department) > 0 {
			var departments []models.Department
			if err := tx.
				Where("name IN ? AND company_profile_id = ?", req.Department, companyProfileID).
				Find(&departments).Error; err != nil {
				return fmt.Errorf("failed to fetch departments: %w", err)
			}

			if len(departments) == 0 {
				return fmt.Errorf("no departments found for given names")
			}

			workPlan.Departments = departments
		}

		if err := tx.Create(&workPlan).Error; err != nil {
			return fmt.Errorf("failed to create work plan: %w", err)
		}

		if err := s.LogAction(tx, userID, companyProfileID, "created a work plan", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var deptList []dto.DepartmentList
		for _, dep := range workPlan.Departments {
			deptList = append(deptList, dto.DepartmentList{
				ID:   dep.ID.String(),
				Name: dep.Name,
			})
		}

		resp = &dto.WorkPlanPayload{
			ID:          workPlan.ID.String(),
			Name:        workPlan.Name,
			Description: workPlan.Description,
			StartDate:   workPlan.StartDate.Format(layout),
			EndDate:     workPlan.EndDate.Format(layout),
			Status:      workPlan.Status,
			Department:  deptList,
			CreatedBy:   employee.FullName,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *WorkPlanAndWorkTaskService) UpdateWorkPlan(userID, employeeID, companyProfileID, workPlanID uuid.UUID, req dto.WorkPlanRequest, ipAddress string) (*dto.WorkPlanPayload, error) {

	var resp *dto.WorkPlanPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var employee models.Employee
		if err := tx.
			Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found for user ID %s", userID)
		}

		var workPlan models.WorkPlan
		if err := tx.
			Preload("Departments").
			Where("id = ? AND company_profile_id = ?", workPlanID, companyProfileID).
			First(&workPlan).Error; err != nil {
			return fmt.Errorf("work plan not found for ID %s", workPlanID)
		}

		allowed := workPlan.CreatedByID == employee.ID
		if !allowed && len(workPlan.Departments) > 0 && employee.DepartmentID != nil {
			for _, d := range workPlan.Departments {
				if d.ID == *employee.DepartmentID {
					allowed = true
					break
				}
			}
		}
		if !allowed {
			return fmt.Errorf("you are not allowed to update this work plan")
		}

		layout := "2006-01-02"
		if req.StartDate != "" {
			startDate, err := time.Parse(layout, req.StartDate)
			if err != nil {
				return fmt.Errorf("invalid start date format, must be YYYY-MM-DD")
			}
			workPlan.StartDate = &startDate
		}
		if req.EndDate != "" {
			endDate, err := time.Parse(layout, req.EndDate)
			if err != nil {
				return fmt.Errorf("invalid end date format, must be YYYY-MM-DD")
			}
			workPlan.EndDate = &endDate
		}
		if req.Name != "" {
			workPlan.Name = req.Name
		}
		if req.Description != "" {
			workPlan.Description = req.Description
		}
		if req.Status != "" {
			workPlan.Status = req.Status
		}

		if len(req.Department) > 0 {
			var departments []models.Department
			if err := tx.
				Where("name IN ? AND company_profile_id = ?", req.Department, companyProfileID).
				Find(&departments).Error; err != nil {
				return fmt.Errorf("failed to fetch departments: %w", err)
			}

			if len(departments) == 0 {
				return fmt.Errorf("no departments found for given names")
			}

			if err := tx.Model(&workPlan).Association("Departments").Replace(departments); err != nil {
				return fmt.Errorf("failed to update department associations: %w", err)
			}
		} else {
			if err := tx.Model(&workPlan).Association("Departments").Clear(); err != nil {
				return fmt.Errorf("failed to clear department associations: %w", err)
			}
		}

		workPlan.UpdatedAt = time.Now()

		if err := tx.Save(&workPlan).Error; err != nil {
			return fmt.Errorf("failed to update work plan: %w", err)
		}

		if err := s.LogAction(tx, userID, companyProfileID,
			fmt.Sprintf("updated work plan %s", workPlan.Name), ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var deptList []dto.DepartmentList
		for _, dep := range workPlan.Departments {
			deptList = append(deptList, dto.DepartmentList{
				ID:   dep.ID.String(),
				Name: dep.Name,
			})
		}

		resp = &dto.WorkPlanPayload{
			ID:          workPlan.ID.String(),
			Name:        workPlan.Name,
			Description: workPlan.Description,
			StartDate:   workPlan.StartDate.Format(layout),
			EndDate:     workPlan.EndDate.Format(layout),
			Status:      workPlan.Status,
			Department:  deptList,
			CreatedBy:   employee.FullName,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *WorkPlanAndWorkTaskService) DeleteWorkPlan(userID, employeeID, companyProfileID, workPlanID uuid.UUID, ipAddress string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var employee models.Employee
		if err := tx.
			Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found for user ID %s", userID)
		}

		var workPlan models.WorkPlan
		if err := tx.
			Preload("Departments").
			Where("id = ? AND company_profile_id = ?", workPlanID, companyProfileID).
			First(&workPlan).Error; err != nil {
			return fmt.Errorf("work plan not found for ID %s", workPlanID)
		}

		allowed := workPlan.CreatedByID == employee.ID
		if !allowed && len(workPlan.Departments) > 0 && employee.DepartmentID != nil {
			for _, d := range workPlan.Departments {
				if d.ID == *employee.DepartmentID {
					allowed = true
					break
				}
			}
		}
		if !allowed {
			return fmt.Errorf("you are not allowed to delete this work plan")
		}

		if err := tx.Model(&workPlan).Association("Departments").Clear(); err != nil {
			return fmt.Errorf("failed to clear department relations: %w", err)
		}

		if err := tx.Delete(&workPlan).Error; err != nil {
			return fmt.Errorf("failed to delete work plan: %w", err)
		}

		if err := s.LogAction(tx, userID, companyProfileID, fmt.Sprintf("deleted work plan %s", workPlan.Name), ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})
}

func (s *WorkPlanAndWorkTaskService) DataWorkPlan(ctx context.Context, userID, companyProfileID uuid.UUID) (*dto.DataWorkPlan, error) {
	var result dto.DataWorkPlan

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var employee models.Employee
		if err := tx.
			Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found for user ID %s", userID)
		}

		var workPlans []models.WorkPlan
		if err := tx.
			Preload("CreatedBy").
			Preload("Departments").
			Where("company_profile_id = ?", companyProfileID).
			Find(&workPlans).Error; err != nil {
			return fmt.Errorf("failed to fetch work plans: %w", err)
		}

		var payloads []dto.WorkPlanPayload
		for _, wp := range workPlans {
			// Tentukan apakah work plan ini boleh dilihat oleh employee
			isVisible := wp.CreatedByID == employee.ID
			if !isVisible && len(wp.Departments) > 0 && employee.DepartmentID != nil {
				for _, d := range wp.Departments {
					if d.ID == *employee.DepartmentID {
						isVisible = true
						break
					}
				}
			}
			if !isVisible {
				continue
			}

			var deptList []dto.DepartmentList
			for _, dep := range wp.Departments {
				deptList = append(deptList, dto.DepartmentList{
					ID:   dep.ID.String(),
					Name: dep.Name,
				})
			}

			payloads = append(payloads, dto.WorkPlanPayload{
				ID:          wp.ID.String(),
				Name:        wp.Name,
				Description: wp.Description,
				StartDate:   wp.StartDate.Format("31 Januari 2006"),
				EndDate:     wp.EndDate.Format("31 Januari 2006"),
				Status:      wp.Status,
				Department:  deptList,
				CreatedBy:   wp.CreatedBy.FullName,
			})
		}

		result = dto.DataWorkPlan{
			Count: len(payloads),
			Data:  payloads,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (s *WorkPlanAndWorkTaskService) DetailWorkPlan(ctx context.Context, userID, companyProfileID, workPlanID uuid.UUID) (*dto.WorkPlanPayload, error) {
	var response *dto.WorkPlanPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var employee models.Employee
		if err := tx.
			Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found for user ID %s", userID)
		}

		var wp models.WorkPlan
		if err := tx.
			Preload("CreatedBy").
			Preload("Departments").
			Where("id = ? AND company_profile_id = ?", workPlanID, companyProfileID).
			First(&wp).Error; err != nil {
			return fmt.Errorf("work plan not found: %w", err)
		}

		isVisible := wp.CreatedByID == employee.ID
		if !isVisible && len(wp.Departments) > 0 && employee.DepartmentID != nil {
			for _, d := range wp.Departments {
				if d.ID == *employee.DepartmentID {
					isVisible = true
					break
				}
			}
		}

		if !isVisible {
			return fmt.Errorf("unauthorized: employee not allowed to view this work plan")
		}

		var deptList []dto.DepartmentList
		for _, dep := range wp.Departments {
			deptList = append(deptList, dto.DepartmentList{
				ID:   dep.ID.String(),
				Name: dep.Name,
			})
		}

		payload := dto.WorkPlanPayload{
			ID:          wp.ID.String(),
			Name:        wp.Name,
			Description: wp.Description,
			StartDate:   wp.StartDate.Format("31 Januari 2006"),
			EndDate:     wp.EndDate.Format("31 Januari 2006"),
			Status:      wp.Status,
			Department:  deptList,
			CreatedBy:   wp.CreatedBy.FullName,
		}

		response = &payload
		return nil
	})

	if err != nil {
		return nil, err
	}

	return response, nil
}

// ====================Task====================

func (s *WorkPlanAndWorkTaskService) CreateWorkTask(userID, employeeID, companyProfileID, workPlanID uuid.UUID, req dto.WorkTaskRequest, ipAddress string) (*dto.WorkTaskPayload, error) {

	var resp *dto.WorkTaskPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var employee models.Employee
		if err := tx.
			Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found for user ID %s", userID)
		}

		var workPlan models.WorkPlan
		if err := tx.
			Preload("Departments").
			Where("id = ? AND company_profile_id = ?", workPlanID, companyProfileID).
			First(&workPlan).Error; err != nil {
			return fmt.Errorf("work plan not found for ID %s", workPlanID)
		}

		layout := "02/01/2006"
		startDate, err := time.Parse(layout, req.StartDate)
		if err != nil {
			return fmt.Errorf("invalid start date format, must be DD/MM/YYYY")
		}
		endDate, err := time.Parse(layout, req.EndDate)
		if err != nil {
			return fmt.Errorf("invalid end date format, must be DD/MM/YYYY")
		}

		status := req.Status
		if status == "" {
			status = "to do"
		}

		workTask := models.WorkTask{
			ID:               uuid.New(),
			CompanyProfileID: companyProfileID,
			WorkPlanID:       workPlanID,
			CreatedByID:      employee.ID,
			Name:             req.Name,
			Status:           status,
			Priority:         req.Priority,
			StartDate:        &startDate,
			EndDate:          &endDate,
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		}

		if err := tx.Create(&workTask).Error; err != nil {
			return fmt.Errorf("failed to create work task: %w", err)
		}

		if len(req.AssignedTo) > 0 {
			var assignedEmployees []models.Employee
			for _, empStr := range req.AssignedTo {
				empID, err := uuid.Parse(empStr)
				if err != nil {
					return fmt.Errorf("invalid assignedTo ID format: %s", empStr)
				}

				var assigned models.Employee
				if err := tx.
					Preload("User").
					Where("id = ? AND company_profile_id = ?", empID, companyProfileID).
					First(&assigned).Error; err != nil {
					return fmt.Errorf("assigned employee not found: %s", empID)
				}
				assignedEmployees = append(assignedEmployees, assigned)
			}

			if err := tx.Model(&workTask).Association("AssignedEmployees").Replace(assignedEmployees); err != nil {
				return fmt.Errorf("failed to assign employees: %w", err)
			}
		}

		if err := s.LogAction(tx, userID, companyProfileID, "created a work task", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var assignedResp []dto.AssignedEmployees
		if len(req.AssignedTo) > 0 {
			var employees []models.Employee
			if err := tx.Preload("User").
				Joins("JOIN work_task_assignees ON work_task_assignees.employee_id = employees.id").
				Where("work_task_assignees.work_task_id = ?", workTask.ID).
				Find(&employees).Error; err == nil {
				for _, e := range employees {
					assignedResp = append(assignedResp, dto.AssignedEmployees{
						ID:       e.ID.String(),
						FullName: e.FullName,
					})
				}
			}
		}

		resp = &dto.WorkTaskPayload{
			ID:         workTask.ID.String(),
			WorkPlanID: workPlan.ID.String(),
			Name:       workTask.Name,
			Status:     workTask.Status,
			Priority:   workTask.Priority,
			StartDate:  workTask.StartDate.Format(layout),
			EndDate:    workTask.EndDate.Format(layout),
			AssignedTo: assignedResp,
			CreatedBy:  employee.FullName,
			CreatedAt:  workTask.CreatedAt.Format(layout),
			UpdatedAt:  workTask.UpdatedAt.Format(layout),
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *WorkPlanAndWorkTaskService) UpdateWorkTask(userID, employeeID, companyProfileID, workPlanID, taskID uuid.UUID, req dto.WorkTaskRequest, ipAddress string) (*dto.WorkTaskPayload, error) {

	var resp *dto.WorkTaskPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var employee models.Employee
		if err := tx.
			Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found")
		}

		var task models.WorkTask
		if err := tx.
			Preload("AssignedEmployees.User").
			Where("id = ? AND work_plan_id = ? AND company_profile_id = ?", taskID, workPlanID, companyProfileID).
			First(&task).Error; err != nil {
			return fmt.Errorf("task not found for ID %s", taskID)
		}

		if task.CreatedByID != employee.ID {
			return fmt.Errorf("you are not authorized to update this task")
		}

		layout := "2006-01-02"
		if req.StartDate != "" {
			startDate, err := time.Parse(layout, req.StartDate)
			if err != nil {
				return fmt.Errorf("invalid start date format")
			}
			task.StartDate = &startDate
		}
		if req.EndDate != "" {
			endDate, err := time.Parse(layout, req.EndDate)
			if err != nil {
				return fmt.Errorf("invalid end date format")
			}
			task.EndDate = &endDate
		}

		if req.Name != "" {
			task.Name = req.Name
		}
		if req.Status != "" {
			task.Status = req.Status
		}
		if req.Priority != "" {
			task.Priority = req.Priority
		}

		if req.AssignedTo != nil {
			var assignedEmployees []models.Employee
			for _, empStr := range req.AssignedTo {
				empID, err := uuid.Parse(empStr)
				if err != nil {
					return fmt.Errorf("invalid assignedTo ID format: %s", empStr)
				}

				var assigned models.Employee
				if err := tx.
					Preload("User").
					Where("id = ? AND company_profile_id = ?", empID, companyProfileID).
					First(&assigned).Error; err != nil {
					return fmt.Errorf("assigned employee not found: %s", empID)
				}
				assignedEmployees = append(assignedEmployees, assigned)
			}

			if err := tx.Model(&task).Association("AssignedEmployees").Replace(assignedEmployees); err != nil {
				return fmt.Errorf("failed to update assigned employees: %w", err)
			}
		}

		task.UpdatedAt = time.Now()

		if err := tx.Save(&task).Error; err != nil {
			return fmt.Errorf("failed to update task: %w", err)
		}

		if err := s.LogAction(tx, userID, companyProfileID, fmt.Sprintf("updated work task %s", task.Name), ipAddress); err != nil {
			return fmt.Errorf("failed to log action")
		}

		var assignedResp []dto.AssignedEmployees
		for _, e := range task.AssignedEmployees {
			assignedResp = append(assignedResp, dto.AssignedEmployees{
				ID:       e.ID.String(),
				FullName: e.FullName,
			})
		}

		resp = &dto.WorkTaskPayload{
			ID:         task.ID.String(),
			WorkPlanID: task.WorkPlanID.String(),
			Name:       task.Name,
			Status:     task.Status,
			Priority:   task.Priority,
			StartDate:  task.StartDate.Format(layout),
			EndDate:    task.EndDate.Format(layout),
			AssignedTo: assignedResp,
			CreatedBy:  employee.FullName,
			CreatedAt:  task.CreatedAt.Format(layout),
			UpdatedAt:  task.UpdatedAt.Format(layout),
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *WorkPlanAndWorkTaskService) DeleteWorkTask(userID, companyProfileID, workPlanID, taskID uuid.UUID, ipAddress string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var workTask models.WorkTask

		if err := tx.
			Where("id = ? AND work_plan_id = ? AND company_profile_id = ?", taskID, workPlanID, companyProfileID).
			First(&workTask).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("work task not found")
			}
			return err
		}

		if err := tx.Delete(&workTask).Error; err != nil {
			return fmt.Errorf("failed to delete work task: %w", err)
		}

		if err := s.LogAction(tx, userID, companyProfileID, "deleted a work task", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})
}

func (s *WorkPlanAndWorkTaskService) DataWorkTask(ctx context.Context, userID, companyProfileID, workPlanID uuid.UUID) (*dto.DataWorkTask, error) {
	var tasks []models.WorkTask

	err := s.DB.
		Preload("AssignedEmployees.User").
		Preload("CreatedBy").
		Where("company_profile_id = ? AND work_plan_id = ?", companyProfileID, workPlanID).
		Order("created_at DESC").
		Find(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch work tasks: %w", err)
	}

	layout := "2006-01-02"
	var payloads []dto.WorkTaskPayload

	for _, t := range tasks {
		var assignedList []dto.AssignedEmployees
		for _, a := range t.AssignedEmployees {
			assignedList = append(assignedList, dto.AssignedEmployees{
				ID:       a.ID.String(),
				FullName: a.FullName,
			})
		}

		var startDateStr, endDateStr string
		if t.StartDate != nil {
			startDateStr = t.StartDate.Format(layout)
		}
		if t.EndDate != nil {
			endDateStr = t.EndDate.Format(layout)
		}

		payload := dto.WorkTaskPayload{
			ID:         t.ID.String(),
			WorkPlanID: t.WorkPlanID.String(),
			Name:       t.Name,
			Status:     t.Status,
			Priority:   t.Priority,
			StartDate:  startDateStr,
			EndDate:    endDateStr,
			AssignedTo: assignedList,
			CreatedBy:  t.CreatedBy.FullName,
			CreatedAt:  t.CreatedAt.Format(layout),
			UpdatedAt:  t.UpdatedAt.Format(layout),
		}

		payloads = append(payloads, payload)
	}

	response := &dto.DataWorkTask{
		Count: len(payloads),
		Data:  payloads,
	}

	return response, nil
}

func (s *WorkPlanAndWorkTaskService) DetailWorkTask(ctx context.Context, userID, companyProfileID, workPlanID, taskID uuid.UUID) (*dto.WorkTaskPayload, error) {
	var task models.WorkTask

	err := s.DB.
		Preload("AssignedEmployees.User").
		Preload("CreatedBy").
		Where("id = ? AND work_plan_id = ? AND company_profile_id = ?", taskID, workPlanID, companyProfileID).
		First(&task).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("work task not found")
		}
		return nil, fmt.Errorf("failed to fetch work task: %w", err)
	}

	layout := "2006-01-02"

	var assignedList []dto.AssignedEmployees
	for _, a := range task.AssignedEmployees {
		assignedList = append(assignedList, dto.AssignedEmployees{
			ID:       a.ID.String(),
			FullName: a.FullName,
		})
	}

	var startDateStr, endDateStr string
	if task.StartDate != nil {
		startDateStr = task.StartDate.Format(layout)
	}
	if task.EndDate != nil {
		endDateStr = task.EndDate.Format(layout)
	}

	response := &dto.WorkTaskPayload{
		ID:         task.ID.String(),
		Name:       task.Name,
		Status:     task.Status,
		Priority:   task.Priority,
		StartDate:  startDateStr,
		EndDate:    endDateStr,
		WorkPlanID: task.WorkPlanID.String(),
		AssignedTo: assignedList,
		CreatedBy:  task.CreatedBy.FullName,
		CreatedAt:  task.CreatedAt.Format(layout),
		UpdatedAt:  task.UpdatedAt.Format(layout),
	}

	return response, nil
}
