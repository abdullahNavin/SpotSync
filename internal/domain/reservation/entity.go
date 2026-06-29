package reservation

import (
	"time"

	"spotsync/internal/domain/user"
	"spotsync/internal/domain/zone"
)

const (
	StatusActive    = "active"
	StatusCompleted = "completed"
	StatusCancelled = "cancelled"
)

type Reservation struct {
	ID           uint             `gorm:"primaryKey" json:"id"`
	UserID       uint             `gorm:"not null;index" json:"user_id"`
	ZoneID       uint             `gorm:"not null;index" json:"zone_id"`
	LicensePlate string           `gorm:"not null;size:15" json:"license_plate"`
	Status       string           `gorm:"type:varchar(20);not null;default:active;check:status IN ('active','completed','cancelled')" json:"status"`
	User         user.User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Zone         zone.ParkingZone `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
}
