package storage

import "github.com/rizwanali02/students-api/internal/types"

type Storage interface {
	CreateStudent(name string, email string, age int) (int64, error)
	CheckEmailId(emailId string) (bool, error)
	GetStudentById(id int64) (types.Student, error)
	GetStdList() ([]types.Student, error)
	UpdateStudentById(id int64, name string, age int) (types.Student, error)
	DeleteStdById(id int64) (bool, error)
}
