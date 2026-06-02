package user

import (
	"errors"

	"github.com/google/uuid"

	"carcarepro/apps/api/internal/apperror"
	"carcarepro/apps/api/internal/authctx"
	"carcarepro/apps/api/internal/pagination"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return Service{repo: repo}
}

func (s Service) List(actor authctx.Actor, page pagination.Query, query string) ([]Response, pagination.Page, error) {
	filters := ListFilters{
		CompanyID: actor.CompanyID,
		Query:     query,
	}

	if actor.Role != authctx.RoleCompanyOwner {
		if actor.Role != authctx.RoleBranchManager {
			return nil, pagination.Page{}, apperror.Forbidden("User list is not allowed")
		}
		if len(actor.BranchIDs) == 0 && !actor.AllBranches {
			return []Response{}, page.ToPage(0), nil
		}
		if !actor.AllBranches {
			filters.BranchIDs = actor.BranchIDs
		}
	}

	users, total, err := s.repo.List(filters, page)
	if err != nil {
		return nil, pagination.Page{}, apperror.Internal("User list failed")
	}

	return toResponses(users), page.ToPage(total), nil
}

func (s Service) Create(actor authctx.Actor, req CreateRequest) (Response, error) {
	if !actor.HasRole(authctx.RoleCompanyOwner) {
		return Response{}, apperror.Forbidden("Only Company Owner can create users")
	}

	user := User{
		ID:        uuid.NewString(),
		CompanyID: actor.CompanyID,
		Name:      req.Name,
		Email:     req.Email,
		Phone:     req.Phone,
		Role:      req.Role,
		IsActive:  true,
	}

	created, err := s.repo.Create(user, req.BranchIDs)
	if err != nil {
		return Response{}, apperror.Internal("User create failed")
	}

	return toResponse(created), nil
}

func (s Service) Update(actor authctx.Actor, userID string, req UpdateRequest) (Response, error) {
	if !actor.HasRole(authctx.RoleCompanyOwner) {
		return Response{}, apperror.Forbidden("Only Company Owner can update users")
	}

	user, err := s.repo.FindByID(actor.CompanyID, userID)
	if err != nil {
		return Response{}, mapError(err)
	}

	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Phone != nil {
		user.Phone = req.Phone
	}
	if req.Role != nil {
		user.Role = *req.Role
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	updated, err := s.repo.Update(user, req.BranchIDs, req.BranchIDs != nil)
	if err != nil {
		return Response{}, apperror.Internal("User update failed")
	}

	return toResponse(updated), nil
}

func (s Service) Delete(actor authctx.Actor, userID string) error {
	if !actor.HasRole(authctx.RoleCompanyOwner) {
		return apperror.Forbidden("Only Company Owner can delete users")
	}

	user, err := s.repo.FindByID(actor.CompanyID, userID)
	if err != nil {
		return mapError(err)
	}

	if err := s.repo.Delete(user); err != nil {
		return apperror.Internal("User delete failed")
	}

	return nil
}

func mapError(err error) error {
	if errors.Is(err, ErrNotFound) {
		return apperror.NotFound("User not found")
	}
	return apperror.Internal("User operation failed")
}
