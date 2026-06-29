package reservation

import (
	"errors"

	"spotsync/internal/domain/zone"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrReservationNotFound = errors.New("reservation not found")
	ErrZoneFull            = errors.New("parking zone is full")
	ErrActiveLicensePlate  = errors.New("license plate already has an active reservation")
)

type Repository interface {
	CreateWithCapacityLock(reservation *Reservation) error
	GetByID(id uint) (*Reservation, error)
	ListByUser(userID uint) ([]Reservation, error)
	ListAll() ([]Reservation, error)
	Cancel(reservation *Reservation) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CreateWithCapacityLock(reservation *Reservation) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var parkingZone zone.ParkingZone
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&parkingZone, reservation.ZoneID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return zone.ErrZoneNotFound
			}
			return err
		}

		var activePlateCount int64
		if err := tx.Model(&Reservation{}).
			Where("license_plate = ? AND status = ?", reservation.LicensePlate, StatusActive).
			Count(&activePlateCount).Error; err != nil {
			return err
		}
		if activePlateCount > 0 {
			return ErrActiveLicensePlate
		}

		var activeCount int64
		if err := tx.Model(&Reservation{}).
			Where("zone_id = ? AND status = ?", reservation.ZoneID, StatusActive).
			Count(&activeCount).Error; err != nil {
			return err
		}
		if activeCount >= int64(parkingZone.TotalCapacity) {
			return ErrZoneFull
		}

		reservation.Status = StatusActive
		return tx.Create(reservation).Error
	})
}

func (r *repository) GetByID(id uint) (*Reservation, error) {
	var reservation Reservation
	if err := r.db.First(&reservation, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrReservationNotFound
		}
		return nil, err
	}
	return &reservation, nil
}

func (r *repository) ListByUser(userID uint) ([]Reservation, error) {
	var reservations []Reservation
	err := r.db.Preload("Zone").Where("user_id = ?", userID).Order("id DESC").Find(&reservations).Error
	return reservations, err
}

func (r *repository) ListAll() ([]Reservation, error) {
	var reservations []Reservation
	err := r.db.Preload("User").Preload("Zone").Order("id DESC").Find(&reservations).Error
	return reservations, err
}

func (r *repository) Cancel(reservation *Reservation) error {
	reservation.Status = StatusCancelled
	return r.db.Save(reservation).Error
}
