package company

import (
	"errors"

	"carcarepro/apps/api/internal/apperror"
	"carcarepro/apps/api/internal/authctx"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return Service{repo: repo}
}

func (s Service) GetCurrent(actor authctx.Actor) (Response, error) {
	company, err := s.repo.FindByID(actor.CompanyID)
	if err != nil {
		return Response{}, mapError(err)
	}

	return toResponse(company), nil
}

func (s Service) UpdateCurrent(actor authctx.Actor, req UpdateRequest) (Response, error) {
	if !actor.HasRole(authctx.RoleCompanyOwner) {
		return Response{}, apperror.Forbidden("Only Company Owner can update company settings")
	}

	company, err := s.repo.FindByID(actor.CompanyID)
	if err != nil {
		return Response{}, mapError(err)
	}

	if req.Name != nil {
		company.Name = *req.Name
	}
	if req.LegalName != nil {
		company.LegalName = req.LegalName
	}
	if req.Phone != nil {
		company.Phone = req.Phone
	}
	if req.Email != nil {
		company.Email = req.Email
	}

	company, err = s.repo.Update(company)
	if err != nil {
		return Response{}, mapError(err)
	}

	return toResponse(company), nil
}

func mapError(err error) error {
	if errors.Is(err, ErrNotFound) {
		return apperror.NotFound("Company not found")
	}
	return apperror.Internal("Company operation failed")
}
