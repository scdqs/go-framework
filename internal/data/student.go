package data

import (
	"context"
	"database/sql"

	"goframework/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

type studentRepo struct {
	data *Data
	log  *log.Helper
}

// NewStudentRepo .
func NewStudentRepo(data *Data, logger log.Logger) biz.StudentRepo {
	return &studentRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *studentRepo) Save(ctx context.Context, s *biz.Student) (int64, error) {
	query := "INSERT INTO students (name, age, sex) VALUES (?, ?, ?)"
	result, err := r.data.db.ExecContext(ctx, query, s.Name, s.Age, s.Sex)
	if err != nil {
		return 0, err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	
	return id, nil
}

func (r *studentRepo) Update(ctx context.Context, s *biz.Student) error {
	query := "UPDATE students SET name = ?, age = ?, sex = ? WHERE id = ?"
	_, err := r.data.db.ExecContext(ctx, query, s.Name, s.Age, s.Sex, s.ID)
	return err
}

func (r *studentRepo) Delete(ctx context.Context, id int64) error {
	query := "DELETE FROM students WHERE id = ?"
	_, err := r.data.db.ExecContext(ctx, query, id)
	return err
}

func (r *studentRepo) FindByID(ctx context.Context, id int64) (*biz.Student, error) {
	query := "SELECT id, name, age, sex FROM students WHERE id = ?"
	row := r.data.db.QueryRowContext(ctx, query, id)
	
	var s biz.Student
	err := row.Scan(&s.ID, &s.Name, &s.Age, &s.Sex)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	
	return &s, nil
}

func (r *studentRepo) ListAll(ctx context.Context) ([]*biz.Student, error) {
	query := "SELECT id, name, age, sex FROM students"
	rows, err := r.data.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var students []*biz.Student
	for rows.Next() {
		var s biz.Student
		if err := rows.Scan(&s.ID, &s.Name, &s.Age, &s.Sex); err != nil {
			return nil, err
		}
		students = append(students, &s)
	}
	
	if err := rows.Err(); err != nil {
		return nil, err
	}
	
	return students, nil
}
