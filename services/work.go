package services

import (
	"lab-library/models"
	"lab-library/repos"
)

type WorkService struct {
	repo *repos.WorkRepo
}

func NewWorkService(repo *repos.WorkRepo) *WorkService {
	return &WorkService{
		repo: repo,
	}
}

func (s *WorkService) GetAll() ([]models.Work, error) {
	return s.repo.FindAll()
}
