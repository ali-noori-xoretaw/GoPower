package models

import (
	"errors"
	"time"
)

type ConsumerMeter struct {
	ID           string       `gorm:"primaryKey;size:64" json:"id"`
	Name         string       `gorm:"not null;size:128" json:"name"`
	Type         ConsumerType `gorm:"not null;size:32" json:"type"`
	ContractedMW float64      `gorm:"not null" json:"contracted_mw"`
	CurrentLoad  float64      `gorm:"not null;default:0" json:"current_load_mw"`
	IsConnected  bool         `gorm:"not null" json:"is_connected"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

type CMErr struct {
	ve  ValidationError
	err error
}

func (v CMErr) Error() string {
	return v.ve.Error()
}

func (v CMErr) Unwrap() []error {
	return []error{v.ve, v.err}
}

func (c *ConsumerMeter) Validate() error {
	if c.ID == "" {
		return CMErr{
			ve: ValidationError{
				Field:  "ID",
				Reason: ErrInvalidConsumerID.Error(),
			},
			err: ErrInvalidConsumerID,
		}
	}
	if c.Name == "" {
		return CMErr{
			ve: ValidationError{
				Field:  "Name",
				Reason: ErrEmptyConsumerName.Error(),
			},
			err: ErrEmptyConsumerName,
		}
	}
	if c.Type != ConsumerResidential && c.Type != ConsumerCommercial && c.Type != ConsumerIndustrial {
		return CMErr{
			ve: ValidationError{
				Field: "Type",
				//Reason: "consumer Type must be one of ConsumerResidential, ConsumerCommercial, ConsumerIndustrial",
				Reason: ErrInvalidConsumerType.Error(),
			},
			err: ErrInvalidConsumerType,
		}
	}
	if c.ContractedMW <= 0 {
		return CMErr{
			ve: ValidationError{
				Field:  "ContractedMW",
				Reason: ErrInvalidContractedMW.Error(),
			},
			err: ErrInvalidContractedMW,
		}
	}
	if c.CurrentLoad < 0 || c.CurrentLoad > c.ContractedMW {
		return CMErr{
			ve: ValidationError{
				Field:  "CurrentLoad",
				Reason: "consumer CurrentLoad cannot be null",
			},
			err: errors.New("CurrentLoad must be in range 0 to Contracted MW"),
		}
	}

	return nil
}
