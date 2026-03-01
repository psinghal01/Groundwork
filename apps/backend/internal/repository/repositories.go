package repository

import "github.com/psinghal01/Groundwork/apps/backend/internal/server"

type Repositories struct{}

func NewRepositories(s *server.Server) *Repositories {
	return &Repositories{}
}
