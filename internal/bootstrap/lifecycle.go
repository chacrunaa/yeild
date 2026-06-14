package bootstrap

import (
	"template-service/internal/bootstrap/data"
	"template-service/internal/bootstrap/loaders"
	msg "template-service/internal/constants/technical/system/message"
	"log"
)

// MustLoadConfig loads the application configuration.
// Terminates the application on error.
func MustLoadConfig() data.Config {
	cfg, err := loaders.LoadConfig()
	if err != nil {
		log.Fatal(msg.ConfigMustLoadFailed, err)
	}
	return cfg
}
