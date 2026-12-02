package main

import (
	"github.com/suzupala/gator/internal/config"
	"github.com/suzupala/gator/internal/database"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}
