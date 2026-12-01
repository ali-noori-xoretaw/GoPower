package repository

import (
	"GoPower/models"
	"errors"

	"gorm.io/gorm"
)

type ConsumerRepository interface {
	Create(consumer *models.ConsumerMeter) error
	GetByID(id string) (*models.ConsumerMeter, error)
	ListAll() ([]models.ConsumerMeter, error)
	Update(consumer *models.ConsumerMeter) error
	Delete(id string) error
}

type GormConsumerRepository struct {
	db *gorm.DB
}

func NewConsumerRepository(db *gorm.DB) *GormConsumerRepository {
	return &GormConsumerRepository{db: db}
}

func (r *GormConsumerRepository) Create(consumer *models.ConsumerMeter) error {
	if err := consumer.Validate(); err != nil {
		return err
	}
	var c models.ConsumerMeter
	if result := r.db.First(&c, "id = ?", consumer.ID); result.RowsAffected > 0 {
		return models.ErrDuplicateConsumerID
	}

	return r.db.Create(consumer).Error
}

func (r *GormConsumerRepository) GetByID(id string) (*models.ConsumerMeter, error) {
	if id == "" {
		return nil, models.ErrInvalidConsumerID
	}
	var c models.ConsumerMeter
	result := r.db.First(&c, "id = ?", id)
	if result.RowsAffected < 1 {
		return nil, models.ErrConsumerNotFound
	}
	return &c, nil
}

func (r *GormConsumerRepository) ListAll() ([]models.ConsumerMeter, error) {
	var list []models.ConsumerMeter
	if err := r.db.Order("created_at").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *GormConsumerRepository) Update(consumer *models.ConsumerMeter) error {
	if err := consumer.Validate(); err != nil {
		return err
	}
	var existing models.ConsumerMeter
	if err := r.db.Where("id = ?", consumer.ID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.ErrConsumerNotFound
		}
		return err
	}
	return r.db.Save(consumer).Error
}

func (r *GormConsumerRepository) Delete(id string) error {
	if r.db.Where("id = ?", id).Delete(&models.ConsumerMeter{}).RowsAffected < 1 {
		return models.ErrConsumerNotFound
	}
	return nil
}
