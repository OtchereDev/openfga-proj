package users

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/OtchereDev/openfga-proj/internal/models"
	. "github.com/OtchereDev/openfga-proj/internal/openfga"
	. "github.com/OtchereDev/openfga-proj/internal/roles"
	"gorm.io/gorm"
)

// Enhanced User service with OpenFGA integration
type UserService struct {
	db         *gorm.DB
	FgaService *OpenFGAService
}

func NewUserService(db *gorm.DB, fgaService *OpenFGAService) *UserService {
	return &UserService{
		db:         db,
		FgaService: fgaService,
	}
}

// Create user with role assignment
func (us *UserService) CreateUser(ctx context.Context, user *models.User) error {
	// Create user in database
	if err := us.db.Create(user).Error; err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	// Assign role in OpenFGA
	userIDStr := fmt.Sprintf("%d", user.ID)
	if err := us.FgaService.AssignRole(ctx, userIDStr, user.Role); err != nil {
		// Rollback user creation if FGA assignment fails
		us.db.Delete(user)
		return fmt.Errorf("failed to assign role in OpenFGA: %w", err)
	}

	return nil
}

// Check if user has specific permission
func (us *UserService) HasPermission(ctx context.Context, userID uint, permission Permission) (bool, error) {
	userIDStr := fmt.Sprintf("%d", userID)
	return us.FgaService.CheckPermission(ctx, userIDStr, permission)
}

// Grant additional permission to user
func (us *UserService) GrantPermission(ctx context.Context, userID uint, permission Permission) error {
	userIDStr := fmt.Sprintf("%d", userID)
	return us.FgaService.GrantPermission(ctx, userIDStr, permission)
}

// Revoke permission from user
func (us *UserService) RevokePermission(ctx context.Context, userID uint, permission Permission) error {
	userIDStr := fmt.Sprintf("%d", userID)
	return us.FgaService.RevokePermission(ctx, userIDStr, permission)
}

// Check multiple permissions at once
func (us *UserService) CheckPermissions(ctx context.Context, userID uint, permissions []Permission) (map[Permission]bool, error) {
	userIDStr := fmt.Sprintf("%d", userID)
	return us.FgaService.BatchCheckPermissions(ctx, userIDStr, permissions)
}

// Middleware for permission checking
func (us *UserService) RequirePermission(permission Permission) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract user ID from context/JWT token
			userID := getUserIDFromContext(r.Context())

			if userID == 0 {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			hasPermission, err := us.HasPermission(r.Context(), userID, permission)
			if err != nil {
				log.Printf("Permission check error: %v", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			if !hasPermission {
				http.Error(w, "Forbidden: Insufficient permissions", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// Helper function to extract user ID from context
func getUserIDFromContext(ctx context.Context) uint {
	if userID, ok := ctx.Value("user_id").(uint); ok {
		return userID
	}
	return 0
}

// Update your demo function
func (us *UserService) DemonstrateUsageScenarios(ctx context.Context, radiologistID uint) {

	// Check if user already has the permission
	hasVerify, err := us.HasPermission(ctx, radiologistID, VerifyReports)
	if err != nil {
		log.Printf("Failed to check verify permission: %v", err)
		return
	}

	if !hasVerify {
		// Only grant if they don't have it
		err = us.GrantPermission(ctx, radiologistID, VerifyReports)
		if err != nil {
			log.Printf("Failed to grant verify permission: %v", err)
			return
		}
		log.Printf("Granted verify permission to radiologist")
	} else {
		log.Printf("Radiologist already has verify permission (from role)")
	}

	// Now revoke it to demonstrate removal
	err = us.RevokePermission(ctx, radiologistID, VerifyReports)
	if err != nil {
		log.Printf("Failed to revoke verify permission: %v", err)
	} else {
		log.Printf("Successfully revoked verify permission")
	}
}
