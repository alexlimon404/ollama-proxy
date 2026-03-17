package service

import (
	"errors"
	"ollama-proxy/database"
	"ollama-proxy/database/model"
	"ollama-proxy/util"
)

type UserService struct{}

func (s *UserService) GetAll() ([]*model.User, error) {
	var users []*model.User
	err := database.DB.Order("id asc").Find(&users).Error
	return users, err
}

func (s *UserService) GetByID(id uint) (*model.User, error) {
	var u model.User
	err := database.DB.First(&u, id).Error
	return &u, err
}

func (s *UserService) GetByUsername(username string) (*model.User, error) {
	var u model.User
	err := database.DB.Where("username = ?", username).First(&u).Error
	return &u, err
}

func (s *UserService) CheckCredentials(username, password string) (*model.User, error) {
	u, err := s.GetByUsername(username)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}
	if !util.CheckPassword(password, u.Password) {
		return nil, errors.New("invalid credentials")
	}
	return u, nil
}

func (s *UserService) Create(username, password string) (*model.User, error) {
	hash, err := util.HashPassword(password)
	if err != nil {
		return nil, err
	}
	u := &model.User{Username: username, Password: hash}
	err = database.DB.Create(u).Error
	return u, err
}

func (s *UserService) ChangePassword(id uint, newPassword string) error {
	hash, err := util.HashPassword(newPassword)
	if err != nil {
		return err
	}
	return database.DB.Model(&model.User{}).Where("id = ?", id).Update("password", hash).Error
}

func (s *UserService) Delete(id uint) error {
	var count int64
	database.DB.Model(&model.User{}).Count(&count)
	if count <= 1 {
		return errors.New("cannot delete the last admin user")
	}
	return database.DB.Delete(&model.User{}, id).Error
}
