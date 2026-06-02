package user

import "time"

type Response struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     *string   `json:"phone"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"is_active"`
	BranchIDs []string  `json:"branch_ids"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateRequest struct {
	Name              string   `json:"name" binding:"required,min=1,max=255"`
	Email             string   `json:"email" binding:"required,email,max=255"`
	Phone             *string  `json:"phone" binding:"omitempty,max=50"`
	Role              string   `json:"role" binding:"required,oneof=company_owner branch_manager service_advisor technician"`
	BranchIDs         []string `json:"branch_ids"`
	TemporaryPassword *string  `json:"temporary_password" binding:"omitempty,min=8,max=255"`
}

type UpdateRequest struct {
	Name      *string  `json:"name" binding:"omitempty,min=1,max=255"`
	Phone     *string  `json:"phone" binding:"omitempty,max=50"`
	Role      *string  `json:"role" binding:"omitempty,oneof=company_owner branch_manager service_advisor technician"`
	IsActive  *bool    `json:"is_active"`
	BranchIDs []string `json:"branch_ids"`
}

type ListFilters struct {
	CompanyID string
	BranchIDs []string
	Query     string
}

func toResponse(model User) Response {
	return Response{
		ID:        model.ID,
		Name:      model.Name,
		Email:     model.Email,
		Phone:     model.Phone,
		Role:      model.Role,
		IsActive:  model.IsActive,
		BranchIDs: toBranchIDs(model.BranchPermissions),
		CreatedAt: model.CreatedAt.UTC(),
		UpdatedAt: model.UpdatedAt.UTC(),
	}
}

func toResponses(models []User) []Response {
	responses := make([]Response, 0, len(models))
	for _, model := range models {
		responses = append(responses, toResponse(model))
	}
	return responses
}

func toBranchIDs(permissions []UserBranchPermission) []string {
	branchIDs := make([]string, 0, len(permissions))
	for _, permission := range permissions {
		branchIDs = append(branchIDs, permission.BranchID)
	}
	return branchIDs
}
