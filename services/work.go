package services

import (
	"lab-library/models"
	"lab-library/repos"
)

type WorkService struct {
	w_repo *repos.WorkRepo
	q_repo *repos.QuestionRepo
}

func NewWorkService(w_repo *repos.WorkRepo, q_repo *repos.QuestionRepo) *WorkService {
	return &WorkService{
		w_repo: w_repo,
		q_repo: q_repo,
	}
}

func (s *WorkService) GetAll() ([]models.Work, error) {
	return s.w_repo.FindAll()
}

func (s *WorkService) GetOne(work_id int) (models.FullWork, error) {
	var w models.FullWork

}
