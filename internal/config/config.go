package config

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/duanechan/gator/internal/database"
	"github.com/google/uuid"
)

var (
	root, _  = os.UserHomeDir()
	fileName = "/.gatorconfig.json"
)

type Config struct {
	DBUrl           string    `json:"db_url"`
	CurrentUsername string    `json:"current_user_name"`
	CurrentUserID   uuid.UUID `json:"current_user_id"`
}

type State struct {
	DB     *database.Queries
	Config *Config
}

func Read() (*Config, error) {
	body, err := os.ReadFile(root + fileName)
	if err != nil {
		return nil, err
	}

	var config Config
	if err = json.Unmarshal(body, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func (c *Config) SetUser(username string, id uuid.UUID) error {
	c.CurrentUsername = username
	c.CurrentUserID = id

	body, err := json.Marshal(c)
	if err != nil {
		return err
	}

	err = os.WriteFile(root+fileName, body, 0644)
	if err != nil {
		return err
	}

	return nil
}

func (c Config) Display() {
	fmt.Println("Config:")
	fmt.Println(" - DB Url:", c.DBUrl)
	fmt.Println(" - Username:", c.CurrentUsername)
	fmt.Println(" - ID:", c.CurrentUserID)
}
