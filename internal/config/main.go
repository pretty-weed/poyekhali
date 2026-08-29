package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	logger "github.com/pretty-weed/poyekhali/log"
)

const (
	ConfDirName  string = "poyekhali"
	ConfFileName string = "conf.json"
)

// config holds the application configuration settings.
// These values are loaded from a JSON file.
type Config struct {
	GameRoot         string `json:"GameRoot"`
	Save             string `json:"Save"`
	LaunchableVessel string `json:"LaunchableVessel"`
}

func getConfDir(create bool) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {

		home = "."
	}
	confDir := filepath.Join(home, ".config", ConfDirName)
	stat, err := os.Stat(confDir)
	if errors.Is(err, fs.ErrNotExist) {
		if create {
			err := os.MkdirAll(confDir, os.ModeDir|0700)
			if err != nil {
				return "", err
			}
		}

	} else if err == nil && !stat.IsDir() {
		// There's a file here
		return "", fmt.Errorf("%s is a file, can't create conf dir", confDir)
	} else if err != nil {
		return "", err
	}
	return confDir, nil
}

func (c Config) Dump() error {
	logger.Log("Dumping config %v", c)
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("Error marshaling to JSON: %v\n", err)
	}

	cDir, err := getConfDir(true)
	if err != nil {
		return err
	}
	err = os.WriteFile(filepath.Join(cDir, ConfFileName), jsonData, 0644)
	if err != nil {
		return fmt.Errorf("Error writing file: %v\n", err)
	}
	return nil
}

func Load() (Config, error) {
	var Cfg Config

	// Open the configuration file.
	cDir, err := getConfDir(false)
	if err != nil {
		return Cfg, err
	}
	file, err := os.Open(filepath.Join(cDir, ConfFileName))
	if os.IsNotExist(err) {
		// no config file
	} else if err != nil {
		logger.Log("err: %v", err)
	} else {
		defer file.Close()

		// Decode the JSON configuration into the config struct.
		decoder := json.NewDecoder(file)
		err = decoder.Decode(&Cfg)
		if err != nil {
			fmt.Println("Error decoding JSON:", err)
			return Config{}, err
		}
	}
	return Cfg, nil
}
