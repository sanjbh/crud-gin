package repository

import (
	"context"
	"errors"
	"gin-crud-api/internal/domain"
	"gin-crud-api/internal/persistence/models"

	"gorm.io/gorm"
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id uint) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context) ([]domain.User, error)
}

type UserRepositoryGorm struct {
	DB *gorm.DB
}

func NewUserRespositoryGorm(DB *gorm.DB) *UserRepositoryGorm {
	return &UserRepositoryGorm{
		DB,
	}
}

func (r *UserRepositoryGorm) Create(ctx context.Context, user *domain.User) error {
	model := models.UserModel{
		Name:     user.Name,
		Email:    user.Email,
		Password: user.Password,
	}

	result := r.DB.WithContext(ctx).Create(&model)
	if result.Error != nil {
		return result.Error
	}
	user.ID = model.ID
	return nil
}

func (r *UserRepositoryGorm) GetByID(ctx context.Context, id uint) (*domain.User, error) {
	var model models.UserModel
	result := r.DB.WithContext(ctx).First(&model, id)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	} else if result.Error != nil {
		return nil, result.Error
	}

	return &domain.User{
		ID:        model.ID,
		Name:      model.Name,
		Email:     model.Email,
		Password:  model.Password,
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
	}, nil

}

func (r *UserRepositoryGorm) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var model models.UserModel
	result := r.DB.WithContext(ctx).Where("email = ?", email).First(&model)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	} else if result.Error != nil {
		return nil, result.Error
	}

	return &domain.User{
		ID:        model.ID,
		Name:      model.Name,
		Email:     model.Email,
		Password:  model.Password,
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
	}, nil
}

func (r *UserRepositoryGorm) Update(ctx context.Context, user *domain.User) error {
	var model models.UserModel

	if result := r.DB.WithContext(ctx).First(&model, user.ID); result.Error != nil {
		return result.Error
	}

	model.Name = user.Name
	model.Email = user.Email

	if user.Password != "" {
		model.Password = user.Password
	}

	result := r.DB.WithContext(ctx).Save(&model)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (r *UserRepositoryGorm) Delete(ctx context.Context, id uint) error {

	result := r.DB.WithContext(ctx).Delete(&models.UserModel{}, id)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("no record found to delete")
	}
	return nil
}

func (r *UserRepositoryGorm) List(ctx context.Context) ([]domain.User, error) {
	var models []models.UserModel
	if result := r.DB.WithContext(ctx).Find(&models); result.Error != nil {
		return nil, result.Error
	}

	users := make([]domain.User, len(models))

	for i, user := range models {
		users[i] = domain.User{
			ID:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			Password:  user.Password,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		}
	}

	return users, nil
}
