package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type ConfigClass struct {
	Port     string `json:"port"`
	Database struct {
		Port     string `json:"port"`
		Username string `json:"username"`
		Password string `json:"password"`
	} `json:"database"`
}

var Config ConfigClass

func ReadConfig() {
	path, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	configFile, err := os.ReadFile(filepath.Join(path, "config.json"))
	if err != nil {
		panic(err)
	}
	if err = json.Unmarshal(configFile, &Config); err != nil {
		panic(err)
	}
}
