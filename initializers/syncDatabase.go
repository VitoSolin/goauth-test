package initializers

import "github.com/VitoSolin/goauth-test/models"

func SyncDatabase() {
	DB.AutoMigrate(&models.User{})
}
