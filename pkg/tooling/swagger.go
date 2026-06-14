package tooling

import (
	"log"
	"os"
	"os/exec"
)

// MustGenerateSwagger generates the Swagger documentation
// using the external swag tool.
// Terminates the application on error.
func MustGenerateSwagger() {
	log.Println("Generating Swagger documentation")

	cmd := exec.Command("swag", "init", "-g", "main.go", "-d", "cmd/runtime,internal", "-o", "docs")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		log.Fatal("swagger generation failed:", err)
	}

	log.Println("Swagger documentation generated successfully")
}
