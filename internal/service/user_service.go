package service


import (
"go-otp-auth/internal/domain"
"go-otp-auth/internal/repo"
)


type UserService struct{ users *repo.UserRepo }


func NewUserService(users *repo.UserRepo) *UserService { return &UserService{users: users} }


func (s *UserService) Get(id uint) (*domain.User, error) { return s.users.GetByID(id) }


func (s *UserService) List(q domain.ListUsersQuery) ([]domain.User, int64, error) { return s.users.List(q.Search, q.Page, q.PageSize) }