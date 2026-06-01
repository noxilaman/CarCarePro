package branch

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

	if !actor.AllBranches && actor.Role != authctx.RoleCompanyOwner {
		filters.BranchIDs = actor.BranchIDs
	}

	branches, total, err := s.repo.List(filters, page)
	if err != nil {
		return nil, pagination.Page{}, apperror.Internal("Branch list failed")
	}

	return toResponses(branches), page.ToPage(total), nil
}

func (s Service) Create(actor authctx.Actor, req CreateRequest) (Response, error) {
	if !actor.HasRole(authctx.RoleCompanyOwner) {
		return Response{}, apperror.Forbidden("Only Company Owner can create branches")
	}

	branch := Branch{
		ID:        uuid.NewString(),
		CompanyID: actor.CompanyID,
		Name:      req.Name,
		Code:      req.Code,
		Phone:     req.Phone,
		Address:   req.Address,
	}

	created, err := s.repo.Create(branch)
	if err != nil {
		return Response{}, apperror.Internal("Branch create failed")
	}

	return toResponse(created), nil
}

func (s Service) Update(actor authctx.Actor, branchID string, req UpdateRequest) (Response, error) {
	branch, err := s.repo.FindByID(actor.CompanyID, branchID)
	if err != nil {
		return Response{}, mapError(err)
	}

	if !canUpdate(actor, branch.ID) {
		return Response{}, apperror.Forbidden("Branch update is not allowed")
	}

	if req.Name != nil {
		branch.Name = *req.Name
	}
	if req.Code != nil {
		branch.Code = req.Code
	}
	if req.Phone != nil {
		branch.Phone = req.Phone
	}
	if req.Address != nil {
		branch.Address = req.Address
	}

	updated, err := s.repo.Update(branch)
	if err != nil {
		return Response{}, apperror.Internal("Branch update failed")
	}

	return toResponse(updated), nil
}

func (s Service) Delete(actor authctx.Actor, branchID string) error {
	if !actor.HasRole(authctx.RoleCompanyOwner) {
		return apperror.Forbidden("Only Company Owner can delete branches")
	}

	branch, err := s.repo.FindByID(actor.CompanyID, branchID)
	if err != nil {
		return mapError(err)
	}

	if err := s.repo.Delete(branch); err != nil {
		return apperror.Internal("Branch delete failed")
	}

	return nil
}

func canUpdate(actor authctx.Actor, branchID string) bool {
	if actor.HasRole(authctx.RoleCompanyOwner) {
		return true
	}

	return actor.HasRole(authctx.RoleBranchManager) && actor.CanAccessBranch(branchID)
}

func mapError(err error) error {
	if errors.Is(err, ErrNotFound) {
		return apperror.NotFound("Branch not found")
	}
	return apperror.Internal("Branch operation failed")
}
