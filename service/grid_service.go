package service

import (
	"GoPower/models"
	"GoPower/repository"
	"sync"
	"time"

	"gorm.io/gorm"
)

type GridService struct {
	db           *gorm.DB
	stationRepo  repository.StationRepository
	consumerRepo repository.ConsumerRepository
	mu           sync.Mutex
}

func NewGridService(db *gorm.DB, stationRepo repository.StationRepository, consumerRepo repository.ConsumerRepository) *GridService {
	return &GridService{
		db:           db,
		stationRepo:  stationRepo,
		consumerRepo: consumerRepo,
	}
}

func (s *GridService) RecordGeneration(stationID string, outputMW float64) error {
	if outputMW < 0 {
		return models.ErrInvalidAmount
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	station, err := s.stationRepo.GetByID(stationID)
	if err != nil {
		return err
	}
	if !station.IsActive {
		return models.ErrStationInactive
	}
	if outputMW > station.CapacityMW {
		return models.ErrStationOverload
	}
	station.CurrentOutput = outputMW

	return s.stationRepo.Update(station)
}

func (s *GridService) ChargeBattery(stationID string, amountMWh float64) error {
	if amountMWh <= 0 {
		return models.ErrInvalidAmount
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	station, err := s.stationRepo.GetByID(stationID)
	if err != nil {
		return err
	}
	if station.Type != models.StationBattery {
		return models.ErrInvalidStationType
	}
	if !station.IsActive {
		return models.ErrStationInactive
	}
	if station.StoredEnergy+amountMWh > station.MaxStorage {
		return models.ErrStationOverload
	}
	station.StoredEnergy += amountMWh
	return s.stationRepo.Update(station)
}

func (s *GridService) DispatchEnergy(stationID, consumerID string, amountMW float64) (dr *models.DispatchRecord, err error) {
	dr = nil
	err = nil
	if amountMW <= 0 {
		return nil, models.ErrInvalidAmount
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	err = s.db.Transaction(func(tx *gorm.DB) error {
		var station models.PowerStation
		result := tx.First(&station, "id = ?", stationID)
		if result.RowsAffected < 1 {
			return models.ErrStationNotFound
		}
		if !station.IsActive {
			return models.ErrStationInactive
		}

		var consumer models.ConsumerMeter
		result = tx.First(&consumer, "id = ?", consumerID)
		if result.RowsAffected < 1 {
			return models.ErrConsumerNotFound
		}
		if !consumer.IsConnected {
			return models.ErrConsumerDisconnected
		}

		if (station.Type == models.StationBattery && station.StoredEnergy < amountMW) || (station.Type != models.StationBattery && station.CurrentOutput < amountMW) {
			return models.ErrInsufficientEnergy
		}
		if consumer.CurrentLoad+amountMW > consumer.ContractedMW {
			return models.ErrStationOverload
		}
		if station.Type == models.StationBattery {
			station.StoredEnergy -= amountMW
		} else {
			station.CurrentOutput -= amountMW
		}
		consumer.CurrentLoad += amountMW
		if errSave := tx.Save(station).Error; errSave != nil {
			return errSave
		}
		if errSave := tx.Save(consumer).Error; errSave != nil {
			return errSave

		}

		dispRecord := models.DispatchRecord{
			StationID:   stationID,
			ConsumerID:  consumerID,
			AmountMW:    amountMW,
			DeliveredAt: time.Now(),
		}

		if errCreateDR := tx.Create(&dispRecord).Error; errCreateDR != nil {
			return errCreateDR
		}
		dr = &dispRecord
		return nil
	})
	return
}

func (s *GridService) GetGridSummary() (*models.GridSummary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	stations, err := s.stationRepo.ListAll()
	if err != nil {
		return nil, err
	}
	consumers, err := s.consumerRepo.ListAll()
	if err != nil {
		return nil, err
	}
	var totalStations int
	var totalConsumers int
	var totalGenerationMW float64
	var totalCapacityMW float64
	var totalDemandMW float64
	var netBalanceMW float64
	var status models.GridStatus
	stationBreakdown := make(map[models.StationType]int)

	for _, station := range stations {
		totalCapacityMW += station.CapacityMW
		totalGenerationMW += station.CurrentOutput
		if station.IsActive {
			totalStations++
			stationBreakdown[station.Type]++
		}
	}

	for _, consumer := range consumers {
		totalDemandMW += consumer.CurrentLoad
		if consumer.IsConnected {
			totalConsumers++
		}
	}

	netBalanceMW = totalGenerationMW - totalDemandMW
	if netBalanceMW >= 0 {
		status = models.StatusNormal
	} else if netBalanceMW >= -50 {
		status = models.StatusWarning
	} else {
		status = models.StatusCritical
	}
	return &models.GridSummary{
		TotalStations:     totalStations,
		TotalGenerationMW: totalGenerationMW,
		TotalCapacityMW:   totalCapacityMW,
		TotalConsumers:    totalConsumers,
		TotalDemandMW:     totalDemandMW,
		NetBalanceMW:      netBalanceMW,
		Status:            status,
		StationBreakdown:  stationBreakdown,
	}, nil
}
