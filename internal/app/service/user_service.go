package service

import (
	"ainews/internal/model"
	"ainews/internal/repository"
	"ainews/internal/utils"
)

type UserService interface {
	// 用户注册
	Register(username, email, password string) (*model.UserResponse, error)
	
	// 用户登录
	Login(username, password string) (string, *model.UserResponse, error)
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) Register(username, email, password string) (*model.UserResponse, error) {
	// 检查用户名和邮箱是否已存在
	if exists, _ := s.userRepo.ExistsByUsername(username); exists {
		return nil, utils.NewBusinessError("用户名已存在")
	}
	
	if exists, _ := s.userRepo.ExistsByEmail(email); exists {
		return nil, utils.NewBusinessError("邮箱已被注册")
	}
	
	// 密码加密
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}
	
	// 创建用户
	user := &model.User{
		Username: username,
		Email:    email,
		Password: hashedPassword,
	}
	
	createdUser, err := s.userRepo.Create(user)
	if err != nil {
		return nil, err
	}
	
	// 返回用户响应（不包含密码）
	response := &model.UserResponse{
		ID:        createdUser.ID,
		Username:  createdUser.Username,
		Email:     createdUser.Email,
		Avatar:    createdUser.Avatar,
		CreatedAt: createdUser.CreatedAt,
	}
	
	return response, nil
}

func (s *userService) Login(username, password string) (string, *model.UserResponse, error) {
	// 根据用户名获取用户
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return "", nil, err
	}
	
	// 验证密码
	if !utils.CheckPasswordHash(password, user.Password) {
		return "", nil, utils.NewBusinessError("密码错误")
	}
	
	// 生成JWT token
	token, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		return "", nil, err
	}
	
	// 返回用户响应
	response := &model.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Avatar:    user.Avatar,
		CreatedAt: user.CreatedAt,
	}
	
	return token, response, nil
}