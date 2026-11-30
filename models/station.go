package models

import "time"

type PowerStation struct {
	ID            string      `gorm:"primaryKey;size:64" json:"id"`
	Name          string      `gorm:"not null;size:128" json:"name"`
	Type          StationType `gorm:"not null;size:32" json:"type"`
	CapacityMW    float64     `gorm:"not null" json:"capacity_mw"`
	CurrentOutput float64     `gorm:"not null;default:0" json:"current_output_mw"`
	StoredEnergy  float64     `gorm:"not null;default:0" json:"stored_energy_mwh"`
	MaxStorage    float64     `gorm:"not null;default:0" json:"max_storage_mwh"`
	IsActive      bool        `gorm:"not null" json:"is_active"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

func (s *PowerStation) Validate() error {
	// TODO: implement validation logic for PowerStation
	return nil
}
