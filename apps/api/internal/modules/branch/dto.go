package branch

import "time"

type Response struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Code      *string   `json:"code"`
	Phone     *string   `json:"phone"`
	Address   *string   `json:"address"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateRequest struct {
	Name    string  `json:"name" binding:"required,min=1,max=255"`
	Code    *string `json:"code" binding:"omitempty,max=50"`
	Phone   *string `json:"phone" binding:"omitempty,max=50"`
	Address *string `json:"address"`
}

type UpdateRequest struct {
	Name    *string `json:"name" binding:"omitempty,min=1,max=255"`
	Code    *string `json:"code" binding:"omitempty,max=50"`
	Phone   *string `json:"phone" binding:"omitempty,max=50"`
	Address *string `json:"address"`
}

type ListFilters struct {
	CompanyID string
	BranchIDs []string
	Query     string
}

func toResponse(model Branch) Response {
	return Response{
		ID:        model.ID,
		Name:      model.Name,
		Code:      model.Code,
		Phone:     model.Phone,
		Address:   model.Address,
		CreatedAt: model.CreatedAt.UTC(),
		UpdatedAt: model.UpdatedAt.UTC(),
	}
}

func toResponses(models []Branch) []Response {
	responses := make([]Response, 0, len(models))
	for _, model := range models {
		responses = append(responses, toResponse(model))
	}
	return responses
}
