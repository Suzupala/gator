package main

import (
    "context"
    "fmt"
)

func handlerGetUsers(s *state, cmd command) error {
    if len(cmd.args) != 0 {
        return fmt.Errorf("no arguments for 'users' command")
    }
    names, err := s.db.GetUsers(context.Background())
    if err != nil {
        return err
    }
    
    current := s.cfg.CurrentUserName

    for i := 0; i < len(names) ; i++ {
        if names[i] == current {
            fmt.Printf("* %s (current)\n", names[i])
        } else {
            fmt.Printf("* %s\n", names[i])
        }
    }
    return nil
}

