package sqlite

import (
	"database/sql"
	"fmt"

	"github.com/rizwanali02/students-api/internal/config"
	"github.com/rizwanali02/students-api/internal/types"
	_ "modernc.org/sqlite"
)

type Sqlite struct {
	Db *sql.DB
}

func New(cfg *config.Config) (*Sqlite, error) {
	db, err := sql.Open("sqlite", cfg.StoragePath)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS students (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT,
	email TEXT,
	age INTEGER
	)`)

	if err != nil {
		return nil, err
	}

	return &Sqlite{
		Db: db,
	}, nil

}

func (s *Sqlite) CreateStudent(name string, email string, age int) (int64, error) {

	stmt, err := s.Db.Prepare("INSERT INTO students (name, email, age) VALUES (?, ?, ?)")
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(name, email, age)
	if err != nil {
		return 0, err
	}
	lastId, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return lastId, nil

}

func (s *Sqlite) CheckEmailId(emailId string) (bool, error) {
	var exists bool

	query := `SELECT EXISTS(SELECT 1 FROM students WHERE email = ? LIMIT 1)`
	err := s.Db.QueryRow(query, emailId).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil

}

func (s *Sqlite) GetStudentById(id int64) (types.Student, error) {
	stmt, err := s.Db.Prepare("SELECT id,name,email,age from students WHERE id=? LIMIT 1")
	if err != nil {
		return types.Student{}, err
	}

	defer stmt.Close()

	var std types.Student

	err = stmt.QueryRow(id).Scan(&std.Id, &std.Name, &std.Email, &std.Age)
	if err != nil {
		if err == sql.ErrNoRows {
			return types.Student{}, fmt.Errorf("no student found with id %s", fmt.Sprint(id))
		}
		return types.Student{}, fmt.Errorf("query error %w", err)
	}

	return std, nil

}

func (s *Sqlite) GetStdList() ([]types.Student, error) {
	stmt, err := s.Db.Prepare("SELECT id , name , email ,age FROM students")
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var stds []types.Student

	for rows.Next() {
		var std types.Student
		err := rows.Scan(&std.Id, &std.Name, &std.Email, &std.Age)
		if err != nil {
			return nil, err
		}
		stds = append(stds, std)
	}
	return stds, nil

}

func (s *Sqlite) UpdateStudentById(id int64, name string, age int) (types.Student, error) {
	stmt, err := s.Db.Prepare("UPDATE students SET name = ?, age = ? WHERE id = ?")
	if err != nil {
		fmt.Println("error 1")
		return types.Student{}, err
	}
	defer stmt.Close()

	res, err := stmt.Exec(name, age, id)
	if err != nil {
		fmt.Println("error 2")
		return types.Student{}, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		fmt.Println("error 3")
		return types.Student{}, nil
	}
	if affected == 0 {
		fmt.Println("error 4")
		return types.Student{}, fmt.Errorf("no student found with id %d", id)
	}

	row := s.Db.QueryRow("SELECT id, name, email, age FROM students WHERE id = ?", id)

	var std types.Student
	err = row.Scan(&std.Id, &std.Name, &std.Email, &std.Age)
	if err != nil {
		fmt.Println("error 5")
		return types.Student{}, err
	}

	return std, nil
}

func (s *Sqlite) DeleteStdById(id int64) (bool, error) {
	res, err := s.Db.Exec("DELETE FROM students WHERE id = ?", id)
	if err != nil {
		return false, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}

	if affected == 0 {
		return false, nil
	}

	return true, nil
}
