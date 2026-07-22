package main

import (
    "fmt"

    "github.com/suzupala/gator/internal/config"
)


func handlerLogin (s *state, cmd command) error {
    if len(cmd.arguments) != 1 {
        return fmt.Sprintf("cmd.arguments not 1")
    }

    err := s.SetUser(cmd.arguments)
    if err != nil {
        return err
    }

    fmt.Printf("User set to %s\n", cmd.arguments)
    return nil
}

