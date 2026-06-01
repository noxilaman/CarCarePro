package company

import "time"

type Response struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	LegalName *string    `json:"legal_name"`
	Phone     *string    `json:"phone"`
	Email     *string    `json:"email"`
	CreatedAt time.Time  `json:"created_at,omitempty"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type UpdateRequest struct {
	Name      *string `json:"name" binding:"omitempty,min=1,max=255"`
	LegalName *string `json:"legal_name" binding:"omitempty,max=255"`
	Phone     *string `json:"phone" binding:"omitempty,max=50"`
	Email     *string `json:"email" binding:"omitempty,email,max=255"`
}

func toResponse(model Company) Response {
	return Response{
		ID:        model.ID,
		Name:      model.Name,
		LegalName: model.LegalName,
		Phone:     model.Phone,
		Email:     model.Email,
		CreatedAt: model.CreatedAt.UTC(),
		UpdatedAt: model.UpdatedAt.UTC(),
	}
}
