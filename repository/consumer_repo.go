package repository

import (
	"GoPower/models"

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
	// TODO: implement Create
	return nil
}

func (r *GormConsumerRepository) GetByID(id string) (*models.ConsumerMeter, error) {
	// TODO: implement GetByID
	return nil, nil
}

func (r *GormConsumerRepository) ListAll() ([]models.ConsumerMeter, error) {
	// TODO: implement ListAll
	return nil, nil
}

func (r *GormConsumerRepository) Update(consumer *models.ConsumerMeter) error {
	// TODO: implement Update
	return nil
}

func (r *GormConsumerRepository) Delete(id string) error {
	// TODO: implement Delete
	return nil
}
