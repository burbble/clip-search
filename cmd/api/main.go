package main

import (
	"log"

	_ "github.com/burbble/clip-search/docs"
	"github.com/burbble/clip-search/internal/app"
	"github.com/burbble/clip-search/internal/config"
)

//	@title		Clip Search
//	@version	1.0.0

//	@BasePath	/api/v1/

// @securityDefinitions.apiKey	Bearer
// @in							header
// @name						Authorization
func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	application, err := app.NewApp(cfg)
	if err != nil {
		log.Fatalf("Failed to create application: %v", err)
	}

	if err := application.Run(); err != nil {
		log.Fatalf("Error running application: %v", err)
	}
}
