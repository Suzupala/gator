package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/suzupala/gator/internal/database"
)

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("too few or too many arguments\n")
	}
	currentTime := time.Now()
	userParams := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
		Name:      cmd.args[0],
	}

	usr, err := s.db.CreateUser(context.Background(), userParams)
	if err != nil {
		return fmt.Errorf("could not create user %q: %w\n", cmd.args[0], err)
	}
    fmt.Printf("Created user with following specifications:\n %+v\n", usr)
	err = s.cfg.SetUser(usr.Name)
	if err != nil {
		return err
	}

	fmt.Printf("Username set to: %s\n", usr.Name)

	return nil
}
