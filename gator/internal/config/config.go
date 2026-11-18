package config

import (
	"encoding/json"
	"fmt"
	"os"

	
)

const configFileName = ".gatorconfig.json"



type Config struct {
    DbURL          		  string `json:"db_url"` 
    CurrentUser           string `json:"current_user_name"` 
}



func getConfigFilePath() (string, error){

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	configPath := fmt.Sprintf("%s/%s", homeDir, configFileName)
	return configPath, nil
}

func write(cfg Config) error{
	// get configPath
	configPath, err := getConfigFilePath() 
	if err != nil {
		return err
	}

	//struct to bytes
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	// write to the file 
	err = os.WriteFile(configPath, data, 0644)
	if err != nil {
		return err
	}
 	return  nil
}



func Read() (Config, error) {
	// get configPath
	configPath, err := getConfigFilePath() 
	if err != nil {
		return Config{}, err
	}

	// Read form file 
	data, err := os.ReadFile(configPath)
	if err != nil {
		return Config{}, err
	}
	
	// unmarchal the json to the struct
	var config Config 
	err = json.Unmarshal(data, &config)

	if err != nil {
		return Config{}, err
	}

	return  config, nil
}

func (c *Config) SetUser(newUser string) error {
	c.CurrentUser = newUser

	err := write(*c)
	if err != nil {
		return err
	}
	return nil
}