package service

import "github.com/es-debug/backend-academy-2024-go-template/internal/repository"

type Service struct {
	Start   *Start
	Profile *Profile
	Track   *Track
}

// function to initialize all services
func Init(repos *repository.Repository) *Service {
	return &Service{
		Start:   &Start{Start: repos.Start},
		Profile: &Profile{Profile: repos.Profile},
		Track:   NewTrack(),
	}
}
