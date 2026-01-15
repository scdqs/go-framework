package biz

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
)

// Student is a Student model.
type Student struct {
	ID   int64
	Name string
	Age  int32
	Sex  string
}

// StudentRepo is a Greater repo.
type StudentRepo interface {
	Save(context.Context, *Student) (int64, error)
	Update(context.Context, *Student) error
	Delete(context.Context, int64) error
	FindByID(context.Context, int64) (*Student, error)
	ListAll(context.Context) ([]*Student, error)
}

// StudentUsecase is a Student usecase.
type StudentUsecase struct {
	repo StudentRepo
	log  *log.Helper
}

// NewStudentUsecase new a Student usecase.
func NewStudentUsecase(repo StudentRepo, logger log.Logger) *StudentUsecase {
	return &StudentUsecase{repo: repo, log: log.NewHelper(logger)}
}

// CreateStudent creates a Student, and returns the new Student ID.
func (uc *StudentUsecase) CreateStudent(ctx context.Context, s *Student) (int64, error) {
	uc.log.WithContext(ctx).Infof("CreateStudent: %v", s.Name)
	return uc.repo.Save(ctx, s)
}

// UpdateStudent updates a Student.
func (uc *StudentUsecase) UpdateStudent(ctx context.Context, s *Student) error {
	uc.log.WithContext(ctx).Infof("UpdateStudent: %v", s.ID)
	return uc.repo.Update(ctx, s)
}

// DeleteStudent deletes a Student.
func (uc *StudentUsecase) DeleteStudent(ctx context.Context, id int64) error {
	uc.log.WithContext(ctx).Infof("DeleteStudent: %v", id)
	return uc.repo.Delete(ctx, id)
}

// GetStudent gets a Student.
func (uc *StudentUsecase) GetStudent(ctx context.Context, id int64) (*Student, error) {
	uc.log.WithContext(ctx).Infof("GetStudent: %v", id)
	return uc.repo.FindByID(ctx, id)
}

// ListStudent lists all Students.
func (uc *StudentUsecase) ListStudent(ctx context.Context) ([]*Student, error) {
	uc.log.WithContext(ctx).Infof("ListStudent")
	return uc.repo.ListAll(ctx)
}
