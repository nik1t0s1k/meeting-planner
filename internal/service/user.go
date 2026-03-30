package service

import "meeting-planner/internal/repository"

// структура сервиса пользователей
type UserService struct {
	Repo repository.UserRepo
}

// конструктор
func NewUserService(r repository.UserRepo) *UserService {
	return &UserService{Repo: r}
}

// метод получения всех пользователей
func (s *UserService) GetAll() ([]repository.User, error) {
	return s.Repo.GetAll()
}