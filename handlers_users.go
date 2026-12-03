package main

/*
contents:
handlerRegister
handlerLogin
handlerGetUsers
handlerReset
*/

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

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("too few or too many arguments")
	}

	_, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("user not found\n")
	}

	err = s.cfg.SetUser(cmd.args[0])
	if err != nil {
		return err
	}

	fmt.Printf("User set to %s\n", cmd.args[0])
	return nil
}

func handlerGetUsers(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("no arguments for 'users' command")
	}
	names, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}

	current := s.cfg.CurrentUserName

	for i := 0; i < len(names); i++ {
		if names[i] == current {
			fmt.Printf("* %s (current)\n", names[i])
		} else {
			fmt.Printf("* %s\n", names[i])
		}
	}
	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.Reset(context.Background())
	if err != nil {
		return err
	}
	fmt.Println("Database reset successfully")
	return nil
}
