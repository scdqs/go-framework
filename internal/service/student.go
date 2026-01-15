package service

import (
	"context"

	pb "goframework/api/helloworld/v1"
	"goframework/internal/biz"
)

type StudentService struct {
	pb.UnimplementedStudentServer

	uc *biz.StudentUsecase
}

func NewStudentService(uc *biz.StudentUsecase) *StudentService {
	return &StudentService{uc: uc}
}

func (s *StudentService) CreateStudent(ctx context.Context, req *pb.CreateStudentRequest) (*pb.CreateStudentReply, error) {
	id, err := s.uc.CreateStudent(ctx, &biz.Student{
		Name: req.Name,
		Age:  req.Age,
		Sex:  req.Sex,
	})
	if err != nil {
		return nil, err
	}
	return &pb.CreateStudentReply{Id: id}, nil
}

func (s *StudentService) UpdateStudent(ctx context.Context, req *pb.UpdateStudentRequest) (*pb.UpdateStudentReply, error) {
	err := s.uc.UpdateStudent(ctx, &biz.Student{
		ID:   req.Id,
		Name: req.Name,
		Age:  req.Age,
		Sex:  req.Sex,
	})
	if err != nil {
		return nil, err
	}
	return &pb.UpdateStudentReply{}, nil
}

func (s *StudentService) DeleteStudent(ctx context.Context, req *pb.DeleteStudentRequest) (*pb.DeleteStudentReply, error) {
	err := s.uc.DeleteStudent(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &pb.DeleteStudentReply{}, nil
}

func (s *StudentService) GetStudent(ctx context.Context, req *pb.GetStudentRequest) (*pb.GetStudentReply, error) {
	student, err := s.uc.GetStudent(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if student == nil {
		return &pb.GetStudentReply{}, nil
	}
	return &pb.GetStudentReply{
		Student: &pb.StudentInfo{
			Id:   student.ID,
			Name: student.Name,
			Age:  student.Age,
			Sex:  student.Sex,
		},
	}, nil
}

func (s *StudentService) ListStudents(ctx context.Context, req *pb.ListStudentsRequest) (*pb.ListStudentsReply, error) {
	students, err := s.uc.ListStudent(ctx)
	if err != nil {
		return nil, err
	}
	results := make([]*pb.StudentInfo, 0, len(students))
	for _, student := range students {
		results = append(results, &pb.StudentInfo{
			Id:   student.ID,
			Name: student.Name,
			Age:  student.Age,
			Sex:  student.Sex,
		})
	}
	return &pb.ListStudentsReply{Results: results}, nil
}
