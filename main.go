package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/openfga/go-sdk/client"
	"gorm.io/gorm"
)

// Your existing User struct with OpenFGA integration
type User struct {
	ID                 uint      `json:"id,omitempty" gorm:"primary_key"`
	FirstName          string    `json:"first_name" validate:"required"`
	LastName           string    `json:"last_name" validate:"required"`
	Email              string    `json:"email" validate:"email"`
	Password           string    `json:"-"`
	PhoneNumber        string    `json:"phone_number" validate:"required,e164"`
	UserPassword       string    `json:"password,omitempty" validate:"required" gorm:"-"`
	LastLogin          time.Time `json:"last_login,omitempty"`
	IsDisabled         bool      `json:"is_disabled" gorm:"default:false"`
	IsDeleted          bool      `json:"is_deleted" gorm:"default:false"`
	Role               string    `json:"role" validate:"required"`
	TitleOnReport      string    `json:"title_on_report"`
	IsAdmin            bool      `json:"is_admin" gorm:"default:false"`
	CanVerify          bool      `json:"can_verify" gorm:"default:false"`
	IsProxy            bool      `json:"is_proxy" gorm:"default:false"`
	SpecialAppointment bool      `json:"special_appointment" gorm:"default:false"`
	CreatedAt          time.Time `json:"created_at,omitempty" gorm:"autoCreateTime"`
	UpdatedAt          time.Time `json:"updated_at,omitempty" gorm:"autoUpdateTime"`
}

// OpenFGA Permission definitions
type Permission string

const (
	// Report permissions
	ViewReports   Permission = "view_reports"
	CreateReports Permission = "create_reports"
	EditReports   Permission = "edit_reports"
	VerifyReports Permission = "verify_reports"
	DeleteReports Permission = "delete_reports"

	// Appointment permissions
	ViewAppointments   Permission = "view_appointments"
	CreateAppointments Permission = "create_appointments"
	EditAppointments   Permission = "edit_appointments"
	DeleteAppointments Permission = "delete_appointments"

	// Financial permissions
	ViewFinancials  Permission = "view_financials"
	EditFinancials  Permission = "edit_financials"
	CreateInvoices  Permission = "create_invoices"
	ProcessPayments Permission = "process_payments"

	// User management permissions
	ViewUsers   Permission = "view_users"
	CreateUsers Permission = "create_users"
	EditUsers   Permission = "edit_users"
	DeleteUsers Permission = "delete_users"

	// Admin permissions
	ManageSystem  Permission = "manage_system"
	ViewAuditLogs Permission = "view_audit_logs"
	ManageRoles   Permission = "manage_roles"
	BackupRestore Permission = "backup_restore"
)

// Role definitions
var UserTypes = struct {
	FrontDesk          string
	Cashier            string
	Radiographer       string
	ReportingAssistant string
	Radiologist        string
	Accountant         string
	Admin              string
}{
	FrontDesk:          "FRONTDESK",
	Cashier:            "CASHIER",
	Radiographer:       "RADIOGRAPHER",
	ReportingAssistant: "REPORTINGASSISTANT",
	Radiologist:        "RADIOLOGIST",
	Accountant:         "ACCOUNTANT",
	Admin:              "ADMIN",
}

// Default role permissions
var DefaultRolePermissions = map[string][]Permission{
	UserTypes.FrontDesk: {
		ViewAppointments,
		CreateAppointments,
		EditAppointments,
		ViewReports,
	},
	UserTypes.Cashier: {
		ViewAppointments,
		ViewFinancials,
		CreateInvoices,
		ProcessPayments,
	},
	UserTypes.Radiographer: {
		ViewAppointments,
		ViewReports,
		CreateReports,
		EditReports,
	},
	UserTypes.ReportingAssistant: {
		ViewReports,
		CreateReports,
		EditReports,
	},
	UserTypes.Radiologist: {
		ViewReports,
		CreateReports,
		EditReports,
		VerifyReports,
		ViewAppointments,
	},
	UserTypes.Accountant: {
		ViewFinancials,
		EditFinancials,
		CreateInvoices,
		ProcessPayments,
		ViewAuditLogs,
	},
	UserTypes.Admin: {
		ViewUsers,
		CreateUsers,
		EditUsers,
		DeleteUsers,
		ManageSystem,
		ViewAuditLogs,
		ManageRoles,
		BackupRestore,
		ViewReports,
		ViewAppointments,
		ViewFinancials,
	},
}

// OpenFGA Service
type OpenFGAService struct {
	client  *client.OpenFgaClient
	storeId string
	modelId string
	db      *gorm.DB
}

// Initialize OpenFGA Service
func NewOpenFGAService(apiUrl, storeId, modelId string, db *gorm.DB) (*OpenFGAService, error) {
	configuration := &client.ClientConfiguration{
		ApiUrl: apiUrl,
	}

	fgaClient := client.NewSdkClient(configuration)

	return &OpenFGAService{
		client:  fgaClient,
		storeId: storeId,
		modelId: modelId,
		db:      db,
	}, nil
}

// Check if user has permission
func (s *OpenFGAService) CheckPermission(ctx context.Context, userID string, permission Permission, resourceType, resourceID string) (bool, error) {
	var relation string

	// Map permissions to OpenFGA relations
	switch permission {
	case ViewReports, ViewAppointments, ViewFinancials, ViewUsers:
		relation = "viewer"
	case CreateReports, EditReports, CreateAppointments, EditAppointments, EditFinancials, CreateUsers, EditUsers:
		relation = "editor"
	case VerifyReports:
		relation = "verifier"
	case DeleteReports, DeleteAppointments, DeleteUsers:
		relation = "owner"
	default:
		// For system-wide permissions, check role membership
		relation = "member"
		resourceType = "role"
		resourceID = permission.String()
	}

	object := fmt.Sprintf("%s:%s", resourceType, resourceID)
	if resourceID == "" {
		object = resourceType
	}

	body := &client.CheckRequest{
		TupleKey: client.CheckRequestTupleKey{
			User:     fmt.Sprintf("user:%s", userID),
			Relation: relation,
			Object:   object,
		},
	}

	data, err := s.client.Check(ctx).Body(*body).Execute()
	if err != nil {
		return false, fmt.Errorf("OpenFGA check failed: %w", err)
	}

	return data.GetAllowed(), nil
}

// Grant permission to user
func (s *OpenFGAService) GrantPermission(ctx context.Context, userID string, permission Permission, resourceType, resourceID string) error {
	relation := s.getRelationForPermission(permission)
	object := fmt.Sprintf("%s:%s", resourceType, resourceID)
	if resourceID == "" {
		object = resourceType
	}

	body := &client.WriteRequest{
		Writes: []client.TupleKey{
			{
				User:     fmt.Sprintf("user:%s", userID),
				Relation: relation,
				Object:   object,
			},
		},
	}

	_, err := s.client.Write(ctx).Body(*body).Execute()
	if err != nil {
		return fmt.Errorf("failed to grant permission: %w", err)
	}

	return nil
}

// Revoke permission from user
func (s *OpenFGAService) RevokePermission(ctx context.Context, userID string, permission Permission, resourceType, resourceID string) error {
	relation := s.getRelationForPermission(permission)
	object := fmt.Sprintf("%s:%s", resourceType, resourceID)
	if resourceID == "" {
		object = resourceType
	}

	body := &client.WriteRequest{
		Deletes: []client.TupleKeyWithoutCondition{
			{
				User:     fmt.Sprintf("user:%s", userID),
				Relation: relation,
				Object:   object,
			},
		},
	}

	_, err := s.client.Write(ctx).Body(*body).Execute()
	if err != nil {
		return fmt.Errorf("failed to revoke permission: %w", err)
	}

	return nil
}

// Assign role to user (creates default permissions)
func (s *OpenFGAService) AssignRole(ctx context.Context, userID, role string) error {
	// First assign user to role
	roleBody := &client.WriteRequest{
		Writes: []client.TupleKey{
			{
				User:     fmt.Sprintf("user:%s", userID),
				Relation: "member",
				Object:   fmt.Sprintf("role:%s", strings.ToLower(role)),
			},
		},
	}

	_, err := s.client.Write(ctx).Body(*roleBody).Execute()
	if err != nil {
		return fmt.Errorf("failed to assign role: %w", err)
	}

	// Grant default permissions for the role
	permissions, exists := DefaultRolePermissions[role]
	if !exists {
		return fmt.Errorf("unknown role: %s", role)
	}

	var writes []client.TupleKey
	for _, permission := range permissions {
		writes = append(writes, client.TupleKey{
			User:     fmt.Sprintf("user:%s", userID),
			Relation: "granted",
			Object:   fmt.Sprintf("permission:%s", permission),
		})
	}

	if len(writes) > 0 {
		permBody := &client.WriteRequest{
			Writes: writes,
		}

		_, err = s.client.Write(ctx).Body(*permBody).Execute()
		if err != nil {
			return fmt.Errorf("failed to grant default permissions: %w", err)
		}
	}

	return nil
}

// List user permissions
func (s *OpenFGAService) ListUserPermissions(ctx context.Context, userID string) ([]Permission, error) {
	// Query for all permissions granted to user
	body := &client.ReadRequest{
		TupleKey: &client.ReadRequestTupleKey{
			User:     fmt.Sprintf("user:%s", userID),
			Relation: "granted",
			Object:   "permission:",
		},
	}

	response, err := s.client.Read(ctx).Body(*body).Execute()
	if err != nil {
		return nil, fmt.Errorf("failed to list permissions: %w", err)
	}

	var permissions []Permission
	for _, tuple := range response.GetTuples() {
		if strings.HasPrefix(tuple.Key.GetObject(), "permission:") {
			permissionStr := strings.TrimPrefix(tuple.Key.GetObject(), "permission:")
			permissions = append(permissions, Permission(permissionStr))
		}
	}

	return permissions, nil
}

// Helper method to map permissions to relations
func (s *OpenFGAService) getRelationForPermission(permission Permission) string {
	switch permission {
	case ViewReports, ViewAppointments, ViewFinancials, ViewUsers:
		return "viewer"
	case CreateReports, EditReports, CreateAppointments, EditAppointments, EditFinancials, CreateUsers, EditUsers:
		return "editor"
	case VerifyReports:
		return "verifier"
	case DeleteReports, DeleteAppointments, DeleteUsers:
		return "owner"
	default:
		return "granted"
	}
}

// Convert Permission to string
func (p Permission) String() string {
	return string(p)
}

// Enhanced User service with OpenFGA integration
type UserService struct {
	db         *gorm.DB
	fgaService *OpenFGAService
}

func NewUserService(db *gorm.DB, fgaService *OpenFGAService) *UserService {
	return &UserService{
		db:         db,
		fgaService: fgaService,
	}
}

// Create user with role assignment
func (us *UserService) CreateUser(ctx context.Context, user *User) error {
	// Create user in database
	if err := us.db.Create(user).Error; err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	// Assign role in OpenFGA
	userIDStr := fmt.Sprintf("%d", user.ID)
	if err := us.fgaService.AssignRole(ctx, userIDStr, user.Role); err != nil {
		// Rollback user creation if FGA assignment fails
		us.db.Delete(user)
		return fmt.Errorf("failed to assign role in OpenFGA: %w", err)
	}

	return nil
}

// Check if user has specific permission
func (us *UserService) HasPermission(ctx context.Context, userID uint, permission Permission) (bool, error) {
	userIDStr := fmt.Sprintf("%d", userID)
	return us.fgaService.CheckPermission(ctx, userIDStr, permission, "permission", permission.String())
}

// Grant additional permission to user
func (us *UserService) GrantPermission(ctx context.Context, userID uint, permission Permission) error {
	userIDStr := fmt.Sprintf("%d", userID)
	return us.fgaService.GrantPermission(ctx, userIDStr, permission, "permission", permission.String())
}

// Revoke permission from user
func (us *UserService) RevokePermission(ctx context.Context, userID uint, permission Permission) error {
	userIDStr := fmt.Sprintf("%d", userID)
	return us.fgaService.RevokePermission(ctx, userIDStr, permission, "permission", permission.String())
}

// Example middleware for permission checking
func (us *UserService) RequirePermission(permission Permission) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract user ID from context/JWT token
			userID := getUserIDFromContext(r.Context()) // Implement this based on your auth system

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
	// Implement based on your authentication system
	// This is a placeholder
	return 0
}

// Example usage
func main() {
	// Initialize database connection
	// db := initDB()

	// Initialize OpenFGA service
	fgaService, err := NewOpenFGAService(
		"http://localhost:8080", // OpenFGA API URL
		"your-store-id",
		"your-model-id",
		nil, // db
	)
	if err != nil {
		log.Fatal("Failed to initialize OpenFGA service:", err)
	}

	// Initialize user service
	// userService := NewUserService(db, fgaService)

	ctx := context.Background()

	// Example: Create user with role
	user := &User{
		FirstName:   "John",
		LastName:    "Doe",
		Email:       "john.doe@example.com",
		Role:        UserTypes.Radiologist,
		PhoneNumber: "+1234567890",
	}

	// err = userService.CreateUser(ctx, user)
	// if err != nil {
	//     log.Printf("Failed to create user: %v", err)
	// }

	// Example: Grant additional permission
	// err = userService.GrantPermission(ctx, user.ID, CreateInvoices)
	// if err != nil {
	//     log.Printf("Failed to grant permission: %v", err)
	// }

	// Example: Check permission
	// hasPermission, err := userService.HasPermission(ctx, user.ID, VerifyReports)
	// if err != nil {
	//     log.Printf("Permission check failed: %v", err)
	// } else {
	//     log.Printf("User has verify reports permission: %v", hasPermission)
	// }

	fmt.Println("OpenFGA integration setup complete!")
}
