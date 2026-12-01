package models

import (
	"errors"
	"time"
)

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

type PSErr struct {
	ve  ValidationError
	err error
}

func (v PSErr) Error() string {
	return v.ve.Error()
}

func (v PSErr) Unwrap() []error {
	return []error{v.ve, v.err}
}

func (s *PowerStation) Validate() error {
	if s.ID == "" {
		return PSErr{
			ve: ValidationError{
				Field:  "ID",
				Reason: ErrInvalidStationID.Error(),
			},
			err: ErrInvalidStationID,
		}
	}
	if s.Name == "" {
		return PSErr{
			ve: ValidationError{
				Field:  "Name",
				Reason: ErrEmptyStationName.Error(),
			},
			err: ErrEmptyStationName,
		}
	}
	if s.Type != StationSolar && s.Type != StationWind && s.Type != StationBattery {
		return PSErr{
			ve: ValidationError{
				Field: "Type",
				//Reason: "Type must be one of StationSolar, StationWind & StationBattery",
				Reason: ErrInvalidStationType.Error(),
			},
			err: ErrInvalidStationType,
		}
	}
	if s.CapacityMW <= 0 {
		return PSErr{
			ve: ValidationError{
				Field:  "CapacityMW",
				Reason: ErrInvalidCapacity.Error(),
			},
			err: ErrInvalidCapacity,
		}
	}
	if s.CapacityMW <= 0 {
		return PSErr{
			ve: ValidationError{
				Field:  "CapacityMW",
				Reason: ErrInvalidCapacity.Error(),
			},
			err: ErrInvalidCapacity,
		}
	}
	if s.CapacityMW <= 0 {
		return PSErr{
			ve: ValidationError{
				Field:  "CapacityMW",
				Reason: ErrInvalidCapacity.Error(),
			},
			err: ErrInvalidCapacity,
		}
	}
	if s.Type == StationBattery {
		if s.MaxStorage <= 0 {
			return PSErr{
				ve: ValidationError{
					Field:  "MaxStorage",
					Reason: "MaxStorage must be positive",
				},
				err: errors.New("MaxStorage must be positive"),
			}
		}
		if s.StoredEnergy < 0 || s.StoredEnergy > s.MaxStorage {
			return PSErr{
				ve: ValidationError{
					Field:  "StoredEnergy",
					Reason: "StoredEnergy must be in range 0 to MaxStorage",
				},
				err: errors.New("StoredEnergy must be in range 0 to MaxStorage"),
			}
		}
	}
	if s.CurrentOutput < 0 || s.CurrentOutput > s.CapacityMW {
		return PSErr{
			ve: ValidationError{
				Field:  "CurrentOutput",
				Reason: "CurrentOutput must be in range 0 to CapacityMW",
			},
			err: errors.New("CurrentOutput must be in range 0 to CapacityMW"),
		}
	}

	return nil
}
