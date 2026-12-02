package main

import (
    "context"
	"fmt"
)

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
