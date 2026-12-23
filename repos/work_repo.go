package repos

import (
	"database/sql"
	"lab-library/models"
)

type WorkRepo struct {
	db *sql.DB
}

func NewWorkRepo(db *sql.DB) *WorkRepo {
	return &WorkRepo{
		db: db,
	}
}

func (r *WorkRepo) FindAll() ([]models.Work, error) {
	rows, err := r.db.Query(
		"SELECT * FROM works",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	works := make([]models.Work, 0)
	for rows.Next() {
		var w models.Work
		err := rows.Scan(
			&w.Id,
			&w.Name,
			&w.SubjectId,
		)
		if err != nil {
			return nil, err
		}
		works = append(works, w)
	}
	return works, nil
}

func (r *WorkRepo) FindOne(workid int) (*models.Work, error) {
	var w models.Work
	err := r.db.QueryRow(
		"SELECT * FROM works WHERE id = ?",
		workid,
	).Scan(&w.Id,
		&w.Name,
		&w.SubjectId)
	if err != nil {
		return nil, err
	}
	return &w, nil
}
