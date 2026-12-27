package domain

import "strings"

type Student struct {
	id   StudentID
	name string
}

func NewStudent(id StudentID, name string) (Student, error) {
	if id == "" {
		return Student{}, ErrEmptyID
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return Student{}, ErrEmptyName
	}
	return Student{id: id, name: name}, nil
}

func (s Student) ID() StudentID { return s.id }

func (s Student) Name() string { return s.name }
