package reservation

import (
	"errors"

	"spotsync/internal/domain/reservation/dto"
	"spotsync/internal/domain/user"
)

var ErrForbiddenCancellation = errors.New("drivers can only cancel their own reservations")

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{repo: repo}
}

func (s *service) Create(userID uint, req dto.CreateReservationRequest) (*dto.CreateReservationResponse, error) {
	reservation := Reservation{
		UserID:       userID,
		ZoneID:       req.ZoneID,
		LicensePlate: req.LicensePlate,
	}
	if err := s.repo.CreateWithCapacityLock(&reservation); err != nil {
		return nil, err
	}
	return toCreateResponse(&reservation), nil
}

func (s *service) ListMine(userID uint) ([]dto.MyReservationResponse, error) {
	reservations, err := s.repo.ListByUser(userID)
	if err != nil {
		return nil, err
	}
	response := make([]dto.MyReservationResponse, 0, len(reservations))
	for i := range reservations {
		response = append(response, *toMyResponse(&reservations[i]))
	}
	return response, nil
}

func (s *service) ListAll() ([]dto.ReservationResponse, error) {
	reservations, err := s.repo.ListAll()
	if err != nil {
		return nil, err
	}
	response := make([]dto.ReservationResponse, 0, len(reservations))
	for i := range reservations {
		response = append(response, *toAdminResponse(&reservations[i]))
	}
	return response, nil
}

func (s *service) Cancel(id uint, userID uint, role string) error {
	reservation, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if role != user.RoleAdmin && reservation.UserID != userID {
		return ErrForbiddenCancellation
	}
	return s.repo.Cancel(reservation)
}

func toCreateResponse(reservation *Reservation) *dto.CreateReservationResponse {
	return &dto.CreateReservationResponse{
		ID:           reservation.ID,
		UserID:       reservation.UserID,
		ZoneID:       reservation.ZoneID,
		LicensePlate: reservation.LicensePlate,
		Status:       reservation.Status,
		CreatedAt:    reservation.CreatedAt,
		UpdatedAt:    reservation.UpdatedAt,
	}
}

func toMyResponse(reservation *Reservation) *dto.MyReservationResponse {
	return &dto.MyReservationResponse{
		ID:           reservation.ID,
		LicensePlate: reservation.LicensePlate,
		Status:       reservation.Status,
		Zone: dto.ZoneSummary{
			ID:   reservation.Zone.ID,
			Name: reservation.Zone.Name,
			Type: reservation.Zone.Type,
		},
		CreatedAt: reservation.CreatedAt,
	}
}

func toAdminResponse(reservation *Reservation) *dto.ReservationResponse {
	return &dto.ReservationResponse{
		ID:           reservation.ID,
		UserID:       reservation.UserID,
		ZoneID:       reservation.ZoneID,
		LicensePlate: reservation.LicensePlate,
		Status:       reservation.Status,
		User: dto.UserSummary{
			ID:    reservation.User.ID,
			Name:  reservation.User.Name,
			Email: reservation.User.Email,
			Role:  reservation.User.Role,
		},
		Zone: dto.ZoneSummary{
			ID:   reservation.Zone.ID,
			Name: reservation.Zone.Name,
			Type: reservation.Zone.Type,
		},
		CreatedAt: reservation.CreatedAt,
		UpdatedAt: reservation.UpdatedAt,
	}
}
