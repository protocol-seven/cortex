package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Profile struct {
	Username string `json:"username"`
	Settings map[string]any `json:"settings"`
}

func (a *App) saveProfile(profile *Profile) error {
	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return err
	}

	profilePath := filepath.Join(a.storage, "profile.json")
	return os.WriteFile(profilePath, data, 0644)
}

func (a *App) loadProfile() (*Profile, error) {
	profilePath := filepath.Join(a.storage, "profile.json")
	
	data, err := os.ReadFile(profilePath)
	if err != nil {
		if os.IsNotExist(err) {
			// Return default profile if none exists
			return &Profile{
				Username: "",
				Settings: make(map[string]any),
			}, nil
		}
		return nil, err
	}

	var profile Profile
	err = json.Unmarshal(data, &profile)
	if err != nil {
		return nil, err
	}

	return &profile, nil
}