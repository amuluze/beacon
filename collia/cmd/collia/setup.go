// Package main
// Date: 2022/11/9 10:18
// Author: Amu
// Description:
package main

import (
	"path/filepath"

	"collia/assets"
	"collia/pkg/compose"
	"collia/pkg/config"
	"collia/pkg/resources"
	"collia/pkg/utils"
)

func runSetup() error {
	if err := setupConfig(prefix, configFile); err != nil {
		return err
	}

	if err := setupResources(prefix); err != nil {
		return err
	}

	if err := setupComposeConfig(prefix); err != nil {
		return err
	}

	return nil
}

func setupConfig(prefix, configFile string) error {
	cfg, err := config.Create(prefix, configFile)
	if err != nil {
		return err
	}
	if err := cfg.Save(); err != nil {
		return err
	}
	return nil
}

func setupResources(prefix string) error {
	beaconConfigDir := filepath.Join(prefix, resources.RootPath, resources.BeaconConfigFolder)
	if err := utils.EnsureDirExists(beaconConfigDir); err != nil {
		return err
	}
	if err := assets.CopyDir(
		filepath.Join(assets.ResourcesDir, resources.BeaconConfigFolder),
		beaconConfigDir,
	); err != nil {
		return err
	}

	beaconNginxDir := filepath.Join(prefix, resources.RootPath, resources.BeaconNginxFolder)
	if err := utils.EnsureDirExists(beaconNginxDir); err != nil {
		return err
	}
	if err := assets.CopyDir(
		filepath.Join(assets.ResourcesDir, resources.BeaconNginxFolder),
		beaconNginxDir,
	); err != nil {
		return err
	}

	return nil
}

func setupComposeConfig(prefix string) error {
	filePath := filepath.Join(prefix, "docker-compose.yml")
	err := compose.GenerateDockerCompose(filePath)
	if err != nil {
		return err
	}
	return nil
}
