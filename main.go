package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/OtchereDev/openfga-proj/internal/models"
	"github.com/OtchereDev/openfga-proj/internal/openfga"
	"github.com/OtchereDev/openfga-proj/internal/roles"
	"github.com/OtchereDev/openfga-proj/internal/users"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Example usage scenarios

// Example main function
func main() {
	dsn := fmt.Sprintf("host=%v user=%v password=%v dbname=%v port=%v sslmode=prefer",
		"localhost", "openfga", "password", "openfga", 5432)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: false,
	})
	if err != nil {
		log.Fatal(err)
	}

	db.AutoMigrate(models.User{})
	fgaService, err := openfga.NewOpenFGAService(
		os.Getenv("OPENFGA_API_URL"), // e.g., "http://localhost:8080"
		os.Getenv("OPENFGA_STORE_ID"),
		os.Getenv("OPENFGA_MODEL_ID"),
		db,
	)
	if err != nil {
		log.Fatal("Failed to initialize OpenFGA service:", err)
	}

	// Initialize user service
	users := users.NewUserService(db, fgaService) // Pass your db connection

	ctx := context.Background()

	// Example: Create user with role
	user := &models.User{
		FirstName:   "Dr. Jane",
		LastName:    "Smith",
		Email:       "jane.smith@hospital.com",
		Role:        roles.UserTypes.Radiologist,
		PhoneNumber: "+1234567890",
	}

	// In a real app, you would create the user
	err = users.CreateUser(ctx, user)
	if err != nil {
		log.Printf("Failed to create user: %v", err)
	}

	fmt.Println("OpenFGA healthcare authorization system initialized successfully!")

	// Demonstrate usage scenarios
	users.DemonstrateUsageScenarios(ctx, user.ID)
}
