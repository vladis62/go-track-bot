package service

type Service struct {
	Track *Track
}

func Init() *Service {
	return &Service{
		Track: NewTrack(),
	}
}
