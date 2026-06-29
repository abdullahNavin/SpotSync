package zone

import (
	"errors"

	"spotsync/internal/domain/zone/dto"

	"gorm.io/gorm"
)

var ErrZoneNotFound = errors.New("parking zone not found")

type Repository interface {
	Create(zone *ParkingZone) error
	Update(zone *ParkingZone) error
	Delete(id uint) error
	GetByID(id uint) (*ParkingZone, error)
	ListWithAvailability() ([]dto.ZoneResponse, error)
	GetWithAvailability(id uint) (*dto.ZoneResponse, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(zone *ParkingZone) error {
	return r.db.Create(zone).Error
}

func (r *repository) Update(zone *ParkingZone) error {
	return r.db.Save(zone).Error
}

func (r *repository) Delete(id uint) error {
	result := r.db.Delete(&ParkingZone{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrZoneNotFound
	}
	return nil
}

func (r *repository) GetByID(id uint) (*ParkingZone, error) {
	var zone ParkingZone
	if err := r.db.First(&zone, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrZoneNotFound
		}
		return nil, err
	}
	return &zone, nil
}

func (r *repository) ListWithAvailability() ([]dto.ZoneResponse, error) {
	var zones []dto.ZoneResponse
	err := r.db.Table("parking_zones").
		Select(`parking_zones.id, parking_zones.name, parking_zones.type, parking_zones.total_capacity, parking_zones.price_per_hour, parking_zones.created_at, parking_zones.updated_at,
			parking_zones.total_capacity - COALESCE(active_counts.active_count, 0) AS available_spots`).
		Joins(`LEFT JOIN (
			SELECT zone_id, COUNT(*) AS active_count
			FROM reservations
			WHERE status = ?
			GROUP BY zone_id
		) AS active_counts ON active_counts.zone_id = parking_zones.id`, "active").
		Order("parking_zones.id ASC").
		Scan(&zones).Error
	return zones, err
}

func (r *repository) GetWithAvailability(id uint) (*dto.ZoneResponse, error) {
	var zone dto.ZoneResponse
	err := r.db.Table("parking_zones").
		Select(`parking_zones.id, parking_zones.name, parking_zones.type, parking_zones.total_capacity, parking_zones.price_per_hour, parking_zones.created_at, parking_zones.updated_at,
			parking_zones.total_capacity - COALESCE(active_counts.active_count, 0) AS available_spots`).
		Joins(`LEFT JOIN (
			SELECT zone_id, COUNT(*) AS active_count
			FROM reservations
			WHERE status = ?
			GROUP BY zone_id
		) AS active_counts ON active_counts.zone_id = parking_zones.id`, "active").
		Where("parking_zones.id = ?", id).
		Scan(&zone).Error
	if err != nil {
		return nil, err
	}
	if zone.ID == 0 {
		return nil, ErrZoneNotFound
	}
	return &zone, nil
}
