package repository

import (
	"GoPower/models"
	"errors"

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
	if err := station.Validate(); err != nil {
		return err
	}
	var s models.PowerStation
	if result := r.db.First(&s, "id = ?", station.ID); result.RowsAffected > 0 {
		return models.ErrDuplicateStationID
	}

	return r.db.Create(station).Error
}

func (r *GormStationRepository) GetByID(id string) (*models.PowerStation, error) {
	if id == "" {
		return nil, models.ErrInvalidStationID
	}
	var s models.PowerStation
	result := r.db.First(&s, "id = ?", id)
	if result.RowsAffected < 1 {
		return nil, models.ErrStationNotFound
	}
	return &s, nil
}

func (r *GormStationRepository) ListAll() ([]models.PowerStation, error) {
	var list []models.PowerStation
	if err := r.db.Order("created_at").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *GormStationRepository) Update(station *models.PowerStation) error {
	if err := station.Validate(); err != nil {
		return err
	}
	var existing models.PowerStation
	if err := r.db.Where("id = ?", station.ID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.ErrStationNotFound
		}
		return err
	}
	return r.db.Save(station).Error
}

func (r *GormStationRepository) Delete(id string) error {
	if r.db.Where("id = ?", id).Delete(&models.PowerStation{}).RowsAffected < 1 {
		return models.ErrStationNotFound
	}
	return nil
}

func (r *GormStationRepository) GetByType(stationType models.StationType) ([]models.PowerStation, error) {
	var list []models.PowerStation
	if err := r.db.Where("type = ?", stationType).Order("created_at").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
