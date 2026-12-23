package repos

import (
	"database/sql"
	"lab-library/models"
)

type QuestionRepo struct {
	db *sql.DB
}

func NewQuestionRepo(db *sql.DB) *QuestionRepo {
	return &QuestionRepo{
		db: db,
	}
}

func (r *QuestionRepo) FindByWorkId(work_id int) ([]models.Question, error) {
	rows, err := r.db.Query(
		"SELECT * FROM questions WHERE work_id = ?",
		work_id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	questions := make([]models.Question, 0)
	for rows.Next() {
		var w models.Question
		err := rows.Scan(
			&w.Id,
			&w.WorkId,
			&w.QuestionTypeId,
			&w.Question,
		)
		if err != nil {
			return nil, err
		}
		questions = append(questions, w)
	}
	return questions, nil
}
