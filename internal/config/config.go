package config

import (
    "encoding/json"
    "os"
    "path/filepath"
)


type Config struct {
    DbUrl string `json:"db_url"`
    CurrentUserName string `"json:"current_user_name"`
}


const configFileName = ".gatorconfig.json"


func getConfigFilePath() (string, error) {
    homeDir, err := os.UserHomeDir()
    if err != nil {
        return "", err
    }
    return filepath.Join(homeDir, configFileName), nil
}


func Read() (Config, error) {
    var cfg Config
    
    filePath, err := getConfigFilePath()
    if err != nil {
        return Config{}, err
    }
    
    file, err := os.Open(filePath)
    if err != nil {
        return Config{}, err
    }
    defer file.Close()

    err = json.NewDecoder(file).Decode(&cfg)
    if err != nil {
        return cfg, err
    }

    return cfg, nil
}


func write(cfg Config) error {
    filePath, err := getConfigFilePath()
    if err != nil {
        return err
    }

    file, err := os.Create(filePath)
    if err != nil {
        return err
    }

    err = json.NewEncoder(file).Encode(cfg)
    if err != nil {
        return err
    }
    return nil
}

func (c *Config) SetUser(userName string) error {
    c.CurrentUserName = userName
    err := write(*c)
    return err
}


