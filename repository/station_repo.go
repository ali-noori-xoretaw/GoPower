package repository

import (
	"GoPower/models"

	"gorm.io/gorm"
)

type StationRepository interface {
	Create(station *models.PowerStation) error
	GetByID(id string) (*models.PowerStation, error)
	ListAll() ([]models.PowerStation, error)
	Update(station *models.PowerStation) error
	Delete(id string) error
	GetByType(stationType models.StationType) ([]models.PowerStation, error)
}

type GormStationRepository struct {
	db *gorm.DB
}

func NewStationRepository(db *gorm.DB) *GormStationRepository {
	return &GormStationRepository{db: db}
}

func (r *GormStationRepository) Create(station *models.PowerStation) error {
	// TODO: implement Create
	return nil
}

func (r *GormStationRepository) GetByID(id string) (*models.PowerStation, error) {
	// TODO: implement GetByID
	return nil, nil
}

func (r *GormStationRepository) ListAll() ([]models.PowerStation, error) {
	// TODO: implement ListAll
	return nil, nil
}

func (r *GormStationRepository) Update(station *models.PowerStation) error {
	// TODO: implement Update
	return nil
}

func (r *GormStationRepository) Delete(id string) error {
	// TODO: implement Delete
	return nil
}

func (r *GormStationRepository) GetByType(stationType models.StationType) ([]models.PowerStation, error) {
	// TODO: implement GetByType
	return nil, nil
}
