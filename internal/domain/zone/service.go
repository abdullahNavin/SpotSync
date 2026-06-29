package zone

import "spotsync/internal/domain/zone/dto"

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{repo: repo}
}

func (s *service) Create(req dto.ZoneRequest) (*dto.ZoneCreatedResponse, error) {
	zone := ParkingZone{
		Name:          req.Name,
		Type:          req.Type,
		TotalCapacity: req.TotalCapacity,
		PricePerHour:  req.PricePerHour,
	}
	if err := s.repo.Create(&zone); err != nil {
		return nil, err
	}
	return &dto.ZoneCreatedResponse{
		ID:            zone.ID,
		Name:          zone.Name,
		Type:          zone.Type,
		TotalCapacity: zone.TotalCapacity,
		PricePerHour:  zone.PricePerHour,
		CreatedAt:     zone.CreatedAt,
		UpdatedAt:     zone.UpdatedAt,
	}, nil
}

func (s *service) Update(id uint, req dto.ZoneRequest) (*dto.ZoneResponse, error) {
	zone, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	zone.Name = req.Name
	zone.Type = req.Type
	zone.TotalCapacity = req.TotalCapacity
	zone.PricePerHour = req.PricePerHour
	if err := s.repo.Update(zone); err != nil {
		return nil, err
	}
	return s.repo.GetWithAvailability(id)
}

func (s *service) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *service) List() ([]dto.ZoneResponse, error) {
	return s.repo.ListWithAvailability()
}

func (s *service) GetByID(id uint) (*dto.ZoneResponse, error) {
	return s.repo.GetWithAvailability(id)
}
