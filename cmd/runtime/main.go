package main

import (
	"template-service/internal"
)

// @title Service Template API
// @version 1.0
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Forkable service template API
// @BasePath /
func main() {
	internal.RunApp()
}
