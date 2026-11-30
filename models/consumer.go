package models

import "time"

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

func (c *ConsumerMeter) Validate() error {
	// TODO: implement validation logic for ConsumerMeter
	return nil
}
