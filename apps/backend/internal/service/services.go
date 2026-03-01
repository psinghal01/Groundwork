package service

import (
	"github.com/psinghal01/Groundwork/apps/backend/internal/lib/job"
	"github.com/psinghal01/Groundwork/apps/backend/internal/repository"
	"github.com/psinghal01/Groundwork/apps/backend/internal/server"
)

type Services struct {
	Auth *AuthService
	Job  *job.JobService
}

func NewServices(s *server.Server, repos *repository.Repositories) (*Services, error) {
	authService := NewAuthService(s)

	return &Services{
		Job:  s.Job,
		Auth: authService,
	}, nil
}
