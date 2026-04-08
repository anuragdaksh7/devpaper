package config

import "devpaper/models"

func SyncDB() {
	err := DB.AutoMigrate(
		&models.User{},
		&models.Paper{},
		&models.Chunk{},
	)
	if err != nil {
		return
	}
}
