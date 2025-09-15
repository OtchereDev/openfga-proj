package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	. "github.com/OtchereDev/openfga-proj/internal/models"
	. "github.com/OtchereDev/openfga-proj/internal/roles"
	. "github.com/OtchereDev/openfga-proj/internal/users"
	"github.com/gorilla/mux"
)

// API handlers with OpenFGA integration using current SDK
type APIHandler struct {
	userService *UserService
}

func NewAPIHandler(userService *UserService) *APIHandler {
	return &APIHandler{
		userService: userService,
	}
}

// Response structures
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

type PermissionRequest struct {
	UserID     uint       `json:"user_id"`
	Permission Permission `json:"permission"`
}

type BatchPermissionCheckRequest struct {
	UserID      uint         `json:"user_id"`
	Permissions []Permission `json:"permissions"`
}

type RoleAssignmentRequest struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
}

type ResourcePermissionRequest struct {
	UserID       uint   `json:"user_id"`
	Relation     string `json:"relation"`
	ResourceType string `json:"resource_type"`
	ResourceID   string `json:"resource_id"`
}

type PermissionCheckResponse struct {
	UserID     uint       `json:"user_id"`
	Permission Permission `json:"permission"`
	Allowed    bool       `json:"allowed"`
}

type BatchPermissionCheckResponse struct {
	UserID  uint                `json:"user_id"`
	Results map[Permission]bool `json:"results"`
}

// Middleware to extract user from JWT/session
func (h *APIHandler) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract user ID from JWT token or session
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			h.sendError(w, "Missing user ID", http.StatusUnauthorized)
			return
		}

		userID, err := strconv.ParseUint(userIDStr, 10, 32)
		if err != nil {
			h.sendError(w, "Invalid user ID", http.StatusBadRequest)
			return
		}

		// Add user ID to context
		ctx := context.WithValue(r.Context(), "user_id", uint(userID))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Permission check middleware
func (h *APIHandler) RequirePermission(permission Permission) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID := r.Context().Value("user_id").(uint)

			hasPermission, err := h.userService.HasPermission(r.Context(), userID, permission)
			if err != nil {
				h.sendError(w, fmt.Sprintf("Permission check failed: %v", err), http.StatusInternalServerError)
				return
			}

			if !hasPermission {
				h.sendError(w, "Insufficient permissions", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// User Management Endpoints

// POST /api/users - Create user
func (h *APIHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		h.sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.userService.CreateUser(r.Context(), &user); err != nil {
		h.sendError(w, fmt.Sprintf("Failed to create user: %v", err), http.StatusInternalServerError)
		return
	}

	h.sendSuccess(w, user)
}

// GET /api/users/{id}/permissions - Get user permissions
func (h *APIHandler) GetUserPermissions(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		h.sendError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	permissions, err := h.userService.FgaService.ListUserPermissions(r.Context(), fmt.Sprintf("%d", userID))
	if err != nil {
		h.sendError(w, fmt.Sprintf("Failed to get permissions: %v", err), http.StatusInternalServerError)
		return
	}

	h.sendSuccess(w, map[string]interface{}{
		"user_id":     userID,
		"permissions": permissions,
	})
}

// POST /api/users/{id}/permissions/grant - Grant permission to user
func (h *APIHandler) GrantPermission(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		h.sendError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Permission Permission `json:"permission"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.userService.GrantPermission(r.Context(), uint(userID), req.Permission); err != nil {
		h.sendError(w, fmt.Sprintf("Failed to grant permission: %v", err), http.StatusInternalServerError)
		return
	}

	h.sendSuccess(w, map[string]interface{}{
		"message":    "Permission granted successfully",
		"user_id":    userID,
		"permission": req.Permission,
	})
}

// POST /api/users/{id}/permissions/revoke - Revoke permission from user
func (h *APIHandler) RevokePermission(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		h.sendError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Permission Permission `json:"permission"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.userService.RevokePermission(r.Context(), uint(userID), req.Permission); err != nil {
		h.sendError(w, fmt.Sprintf("Failed to revoke permission: %v", err), http.StatusInternalServerError)
		return
	}

	h.sendSuccess(w, map[string]interface{}{
		"message":    "Permission revoked successfully",
		"user_id":    userID,
		"permission": req.Permission,
	})
}

// POST /api/users/{id}/permissions/check - Check if user has permission
func (h *APIHandler) CheckPermission(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		h.sendError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Permission Permission `json:"permission"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	hasPermission, err := h.userService.HasPermission(r.Context(), uint(userID), req.Permission)
	if err != nil {
		h.sendError(w, fmt.Sprintf("Permission check failed: %v", err), http.StatusInternalServerError)
		return
	}

	h.sendSuccess(w, PermissionCheckResponse{
		UserID:     uint(userID),
		Permission: req.Permission,
		Allowed:    hasPermission,
	})
}

// POST /api/users/{id}/permissions/batch-check - Check multiple permissions at once
func (h *APIHandler) BatchCheckPermissions(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		h.sendError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var req BatchPermissionCheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	results, err := h.userService.CheckPermissions(r.Context(), uint(userID), req.Permissions)
	if err != nil {
		h.sendError(w, fmt.Sprintf("Batch permission check failed: %v", err), http.StatusInternalServerError)
		return
	}

	h.sendSuccess(w, BatchPermissionCheckResponse{
		UserID:  uint(userID),
		Results: results,
	})
}

// POST /api/users/{id}/role - Assign role to user
func (h *APIHandler) AssignRole(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		h.sendError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.userService.FgaService.AssignRole(r.Context(), fmt.Sprintf("%d", userID), req.Role); err != nil {
		h.sendError(w, fmt.Sprintf("Failed to assign role: %v", err), http.StatusInternalServerError)
		return
	}

	h.sendSuccess(w, map[string]interface{}{
		"message": "Role assigned successfully",
		"user_id": userID,
		"role":    req.Role,
	})
}

// DELETE /api/users/{id}/role - Remove role from user
func (h *APIHandler) RemoveRole(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		h.sendError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.userService.FgaService.RemoveRole(r.Context(), fmt.Sprintf("%d", userID), req.Role); err != nil {
		h.sendError(w, fmt.Sprintf("Failed to remove role: %v", err), http.StatusInternalServerError)
		return
	}

	h.sendSuccess(w, map[string]interface{}{
		"message": "Role removed successfully",
		"user_id": userID,
		"role":    req.Role,
	})
}

// POST /api/users/{id}/resources/grant - Grant resource-specific permission
func (h *APIHandler) GrantResourcePermission(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		h.sendError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var req ResourcePermissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.userService.FgaService.GrantResourcePermission(r.Context(), fmt.Sprintf("%d", userID), req.Relation, req.ResourceType, req.ResourceID); err != nil {
		h.sendError(w, fmt.Sprintf("Failed to grant resource permission: %v", err), http.StatusInternalServerError)
		return
	}

	h.sendSuccess(w, map[string]interface{}{
		"message":       "Resource permission granted successfully",
		"user_id":       userID,
		"relation":      req.Relation,
		"resource_type": req.ResourceType,
		"resource_id":   req.ResourceID,
	})
}

// GET /api/users/{id}/objects/{type} - List objects user can access
func (h *APIHandler) ListUserObjects(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		h.sendError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	objectType := vars["type"]
	relation := r.URL.Query().Get("relation")
	if relation == "" {
		relation = "viewer" // default relation
	}

	objects, err := h.userService.FgaService.ListObjectsUserCanAccess(r.Context(), fmt.Sprintf("%d", userID), relation, objectType)
	if err != nil {
		h.sendError(w, fmt.Sprintf("Failed to list objects: %v", err), http.StatusInternalServerError)
		return
	}

	h.sendSuccess(w, map[string]interface{}{
		"user_id":     userID,
		"object_type": objectType,
		"relation":    relation,
		"objects":     objects,
	})
}

// Protected Resource Endpoints

// GET /api/reports - View reports (requires view_reports permission)
func (h *APIHandler) GetReports(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(uint)

	// Example: List reports user can view
	reports, err := h.userService.FgaService.ListObjectsUserCanAccess(r.Context(), fmt.Sprintf("%d", userID), "viewer", "report")
	if err != nil {
		h.sendError(w, fmt.Sprintf("Failed to get reports: %v", err), http.StatusInternalServerError)
		return
	}

	// Mock report data - in real app, fetch from database using the IDs
	reportData := make([]map[string]interface{}, 0)
	for _, reportID := range reports {
		reportData = append(reportData, map[string]interface{}{
			"id":     reportID,
			"title":  fmt.Sprintf("Report %s", reportID),
			"status": "completed",
		})
	}

	h.sendSuccess(w, reportData)
}

// POST /api/reports - Create report (requires create_reports permission)
func (h *APIHandler) CreateReport(w http.ResponseWriter, r *http.Request) {
	var report map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&report); err != nil {
		h.sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	userID := r.Context().Value("user_id").(uint)
	reportID := "123" // Mock ID - in real app, create in database

	// Grant creator permissions to the report
	err := h.userService.FgaService.GrantResourcePermission(r.Context(), fmt.Sprintf("%d", userID), "owner", "report", reportID)
	if err != nil {
		h.sendError(w, fmt.Sprintf("Failed to grant report ownership: %v", err), http.StatusInternalServerError)
		return
	}

	report["id"] = reportID
	report["creator_id"] = userID
	report["status"] = "draft"

	h.sendSuccess(w, report)
}

// PUT /api/reports/{id}/verify - Verify report (requires verify_reports permission)
func (h *APIHandler) VerifyReport(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	reportID := vars["id"]
	userID := r.Context().Value("user_id").(uint)

	// Check if user can verify this specific report
	canVerify, err := h.userService.FgaService.CheckResourcePermission(r.Context(), fmt.Sprintf("%d", userID), "verifier", "report", reportID)
	if err != nil {
		h.sendError(w, fmt.Sprintf("Permission check failed: %v", err), http.StatusInternalServerError)
		return
	}

	if !canVerify {
		h.sendError(w, "Cannot verify this specific report", http.StatusForbidden)
		return
	}

	h.sendSuccess(w, map[string]interface{}{
		"message":     "Report verified successfully",
		"report_id":   reportID,
		"verified_by": userID,
		"verified_at": "2025-09-15T10:30:00Z",
	})
}

// GET /api/appointments - View appointments (requires view_appointments permission)
func (h *APIHandler) GetAppointments(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(uint)

	// List appointments user can view
	appointments, err := h.userService.FgaService.ListObjectsUserCanAccess(r.Context(), fmt.Sprintf("%d", userID), "viewer", "appointment")
	if err != nil {
		h.sendError(w, fmt.Sprintf("Failed to get appointments: %v", err), http.StatusInternalServerError)
		return
	}

	// Mock appointment data
	appointmentData := make([]map[string]interface{}, 0)
	for _, appointmentID := range appointments {
		appointmentData = append(appointmentData, map[string]interface{}{
			"id":      appointmentID,
			"patient": "Patient Name",
			"date":    "2025-09-16",
			"type":    "X-Ray",
		})
	}

	h.sendSuccess(w, appointmentData)
}

// POST /api/appointments - Create appointment (requires create_appointments permission)
func (h *APIHandler) CreateAppointment(w http.ResponseWriter, r *http.Request) {
	var appointment map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&appointment); err != nil {
		h.sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	userID := r.Context().Value("user_id").(uint)
	appointmentID := "456" // Mock ID

	// Grant creator permissions
	err := h.userService.FgaService.GrantResourcePermission(r.Context(), fmt.Sprintf("%d", userID), "creator", "appointment", appointmentID)
	if err != nil {
		h.sendError(w, fmt.Sprintf("Failed to grant appointment ownership: %v", err), http.StatusInternalServerError)
		return
	}

	appointment["id"] = appointmentID
	appointment["creator_id"] = userID
	appointment["status"] = "scheduled"

	h.sendSuccess(w, appointment)
}

// GET /api/financials - View financial records (requires view_financials permission)
func (h *APIHandler) GetFinancials(w http.ResponseWriter, r *http.Request) {
	financials := []map[string]interface{}{
		{"id": 1, "type": "invoice", "amount": 150.00, "status": "paid"},
		{"id": 2, "type": "payment", "amount": 200.00, "status": "pending"},
	}

	h.sendSuccess(w, financials)
}

// Admin Endpoints

// GET /api/admin/users - View all users (requires view_users permission)
func (h *APIHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	users := []map[string]interface{}{
		{"id": 1, "name": "Dr. Smith", "role": "RADIOLOGIST"},
		{"id": 2, "name": "John Nurse", "role": "FRONTDESK"},
	}

	h.sendSuccess(w, users)
}

// Helper methods
func (h *APIHandler) sendSuccess(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data:    data,
	})
}

func (h *APIHandler) sendError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(APIResponse{
		Success: false,
		Error:   message,
	})
}

// Fixed middleware implementation that returns proper handler function
func (h *APIHandler) RequirePermissionHandler(permission Permission, handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value("user_id").(uint)

		hasPermission, err := h.userService.HasPermission(r.Context(), userID, permission)
		if err != nil {
			log.Printf("Permission check error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		if !hasPermission {
			http.Error(w, "Forbidden: Insufficient permissions", http.StatusForbidden)
			return
		}

		handler(w, r)
	}
}

// Alternative approach - create a wrapper that returns HandlerFunc directly
func (h *APIHandler) WithPermission(permission Permission) func(http.HandlerFunc) http.HandlerFunc {
	return func(handler http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			userID := r.Context().Value("user_id").(uint)

			hasPermission, err := h.userService.HasPermission(r.Context(), userID, permission)
			if err != nil {
				log.Printf("Permission check error: %v", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			if !hasPermission {
				http.Error(w, "Forbidden: Insufficient permissions", http.StatusForbidden)
				return
			}

			handler(w, r)
		}
	}
}

// Setup routes with current OpenFGA patterns
// Fixed route setup using the corrected middleware
func (h *APIHandler) SetupRoutes() *mux.Router {
	r := mux.NewRouter()

	// API prefix
	api := r.PathPrefix("/api").Subrouter()

	// Apply auth middleware to all API routes
	api.Use(h.AuthMiddleware)

	// User management routes (require admin permissions) - FIXED
	adminRoutes := api.PathPrefix("/admin").Subrouter()
	adminRoutes.Use(h.RequirePermission(ViewUsers))
	adminRoutes.HandleFunc("/users", h.GetAllUsers).Methods("GET")

	// User permission management routes - FIXED APPROACH 1
	api.HandleFunc("/users", h.RequirePermissionHandler(CreateUsers, h.CreateUser)).Methods("POST")
	api.HandleFunc("/users/{id}/permissions/grant", h.RequirePermissionHandler(ManageRoles, h.GrantPermission)).Methods("POST")
	api.HandleFunc("/users/{id}/permissions/revoke", h.RequirePermissionHandler(ManageRoles, h.RevokePermission)).Methods("POST")
	api.HandleFunc("/users/{id}/role", h.RequirePermissionHandler(ManageRoles, h.AssignRole)).Methods("POST")
	api.HandleFunc("/users/{id}/role", h.RequirePermissionHandler(ManageRoles, h.RemoveRole)).Methods("DELETE")
	api.HandleFunc("/users/{id}/resources/grant", h.RequirePermissionHandler(ManageRoles, h.GrantResourcePermission)).Methods("POST")

	// Alternative approach using WithPermission wrapper - FIXED APPROACH 2
	api.HandleFunc("/users-alt", h.WithPermission(CreateUsers)(h.CreateUser)).Methods("POST")
	api.HandleFunc("/users/{id}/permissions/grant-alt", h.WithPermission(ManageRoles)(h.GrantPermission)).Methods("POST")

	// Routes that don't need permission checks (anyone authenticated can access)
	api.HandleFunc("/users/{id}/permissions", h.GetUserPermissions).Methods("GET")
	api.HandleFunc("/users/{id}/permissions/check", h.CheckPermission).Methods("POST")
	api.HandleFunc("/users/{id}/permissions/batch-check", h.BatchCheckPermissions).Methods("POST")
	api.HandleFunc("/users/{id}/objects/{type}", h.ListUserObjects).Methods("GET")

	// Resource routes with permission requirements - FIXED
	api.HandleFunc("/reports", h.RequirePermissionHandler(ViewReports, h.GetReports)).Methods("GET")
	api.HandleFunc("/reports", h.RequirePermissionHandler(CreateReports, h.CreateReport)).Methods("POST")
	api.HandleFunc("/reports/{id}/verify", h.RequirePermissionHandler(VerifyReports, h.VerifyReport)).Methods("PUT")

	api.HandleFunc("/appointments", h.RequirePermissionHandler(ViewAppointments, h.GetAppointments)).Methods("GET")
	api.HandleFunc("/appointments", h.RequirePermissionHandler(CreateAppointments, h.CreateAppointment)).Methods("POST")

	api.HandleFunc("/financials", h.RequirePermissionHandler(ViewFinancials, h.GetFinancials)).Methods("GET")

	return r
}

// Example main function with current SDK
func ExampleMain() {
	// Initialize your services (commented out for example)
	// db := initDB()
	// FgaService, err := NewOpenFgaService(
	//     os.Getenv("OPENFGA_API_URL"),
	//     os.Getenv("OPENFGA_STORE_ID"),
	//     os.Getenv("OPENFGA_MODEL_ID"),
	//     db,
	// )
	// if err != nil {
	//     log.Fatal("Failed to initialize OpenFGA:", err)
	// }

	// userService := NewUserService(db, FgaService)
	// apiHandler := NewAPIHandler(userService)
	// router := apiHandler.SetupRoutes()

	// Setup CORS
	// headersOk := handlers.AllowedHeaders([]string{"X-Requested-With", "Content-Type", "Authorization", "X-User-ID"})
	// originsOk := handlers.AllowedOrigins([]string{"*"})
	// methodsOk := handlers.AllowedMethods([]string{"GET", "HEAD", "POST", "PUT", "DELETE", "OPTIONS"})

	// Start server
	fmt.Println("Healthcare OpenFGA API server ready to start on :8000")
	// log.Fatal(http.ListenAndServe(":8000", handlers.CORS(originsOk, headersOk, methodsOk)(router)))
}
