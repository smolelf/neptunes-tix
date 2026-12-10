package api

import (
	"fmt"
	"neptunes-tix/internal/domain"
	"neptunes-tix/internal/service"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// This interface ensures this file only demands the exact methods it needs
type AdminRepo interface {
	GetAdminStats() (map[string]interface{}, error)
	// ScanTicket(ticketID string) (*domain.Ticket, error)
	SearchCustomerByName(name string) ([]domain.User, error)
	GetUnscannedByEmail(email string) ([]domain.Ticket, error)
	BulkCheckIn(ticketIDs []string) error
	RecordLog(userID uint, action, targetID, details string)
	CreateEventStock(req domain.CreateEventRequest) error
	GetEventDetails(eventID uint) (*domain.EventDashboardData, error)
	CreateCoupon(coupon *domain.Coupon) error
	GetAllCoupons() ([]domain.Coupon, error)
	GetCouponByID(id string) (*domain.Coupon, error)
	UpdateCoupon(id string, updateData domain.Coupon) error
	DeleteCoupon(id string) error
	GetAllOrders() ([]domain.Order, error)
	GetAdminOrderDetails(orderID string) (*domain.Order, error)
	GetUserByID(userID string) (*domain.User, error)
	UpdateUserRole(userID string, newRole string) error
	GetUserOrdersAdmin(userID string) ([]domain.Order, error)
	UpdateEventBanner(eventID uint, bannerURL string) error
	AddEventGalleryImage(eventID uint, imageURL string) error
}

func HandleAdminStats(repo AdminRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		stats, err := repo.GetAdminStats()
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to fetch dashboard data"})
			return
		}
		c.JSON(200, stats)
	}
}

func HandleTicketCheckin(bookingSvc *service.BookingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		ticketID := c.Param("id")

		eventIDStr := c.Query("event_id")
		if eventIDStr == "" {
			c.JSON(400, gin.H{"error": "Event ID is required for scanning"})
			return
		}

		var eventID uint
		if _, err := fmt.Sscanf(eventIDStr, "%d", &eventID); err != nil {
			c.JSON(400, gin.H{"error": "Invalid Event ID format"})
			return
		}

		// 🚀 Uses the service to enforce the "Wrong Event" business rule
		ticket, err := bookingSvc.CheckInTicket(ticketID, eventID)
		if err != nil {
			c.JSON(409, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, gin.H{
			"message": "Check-in successful!",
			"data":    ticket,
		})
	}
}

func HandleSearchCustomer(repo AdminRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		nameQuery := c.Query("name")
		users, err := repo.SearchCustomerByName(nameQuery)
		if err != nil {
			c.JSON(500, gin.H{"error": "Search failed"})
			return
		}
		c.JSON(200, users)
	}
}

func HandleTicketLookup(repo AdminRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		email := c.Query("email")
		tickets, err := repo.GetUnscannedByEmail(email)
		if err != nil {
			c.JSON(500, gin.H{"error": "Database error"})
			return
		}
		c.JSON(200, tickets)
	}
}

func HandleBulkCheckin(repo AdminRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.MustGet("userID").(uint)
		var req struct {
			TicketIDs []string `json:"ticket_ids" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "No tickets selected"})
			return
		}
		if err := repo.BulkCheckIn(req.TicketIDs); err != nil {
			c.JSON(500, gin.H{"error": "Failed to update tickets"})
			return
		}

		details := fmt.Sprintf("Checked in %d tickets via email lookup", len(req.TicketIDs))
		repo.RecordLog(userID, "BULK_CHECKIN", "MULTIPLE", details)

		c.JSON(200, gin.H{"message": "Checked in " + fmt.Sprint(len(req.TicketIDs)) + " guests!"})
	}
}

func HandleCreateEvent(bookingSvc *service.BookingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req domain.CreateEventRequest

		// 1. Parse JSON (Handler Job)
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		// 2. Call Service (Business Logic Job)
		if err := bookingSvc.CreateFullEvent(req); err != nil {
			c.JSON(500, gin.H{"error": "Failed to launch event: " + err.Error()})
			return
		}

		// 3. Return Response (Handler Job)
		c.JSON(201, gin.H{"message": "Event launched successfully!"})
	}
}

func HandleDeleteTicket(bookingSvc *service.BookingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := bookingSvc.RemoveTicket(c.Param("id")); err != nil {
			c.JSON(500, gin.H{"error": "Delete failed"})
			return
		}
		c.JSON(200, gin.H{"message": "Ticket deleted"})
	}
}

type CheckoutInput struct {
	EventID      uint                   `json:"event_id" binding:"required"`
	RedeemPoints int                    `json:"redeem_points"`
	CouponCode   string                 `json:"coupon_code"`
	Items        []service.CheckoutItem `json:"items" binding:"required,gt=0"`
}

func HandleCheckout(bookingSvc *service.BookingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input CheckoutInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		// Get User ID from JWT context safely
		userIDVal, exists := c.Get("userID")
		if !exists {
			c.JSON(401, gin.H{"error": "Unauthorized"})
			return
		}

		var userID uint
		switch v := userIDVal.(type) {
		case float64:
			userID = uint(v)
		case uint:
			userID = v
		case int:
			userID = uint(v)
		default:
			c.JSON(400, gin.H{"error": "Invalid user ID format in token"})
			return
		}

		// 🚀 The service now handles multiple items in a single transaction
		order, err := bookingSvc.CreateMultiItemOrder(userID, input.EventID, input.Items, input.RedeemPoints, input.CouponCode)
		if err != nil {
			c.JSON(500, gin.H{"error": "Checkout failed: " + err.Error()})
			return
		}

		c.JSON(201, gin.H{
			"order_id":    order.ID,
			"payment_url": order.PaymentURL,
			"total":       order.TotalAmount,
		})
	}
}

func HandleUserRegistration(bookingSvc *service.BookingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			Name     string `json:"name" binding:"required"`
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required,min=6"`
		}

		// Validate incoming JSON
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(400, gin.H{"error": "Invalid input: " + err.Error()})
			return
		}

		// 1. Create the user & Award 100 Welcome Points
		// Your service already handles hashing and point logs
		user, err := bookingSvc.CreateUser(input.Name, input.Email, input.Password, "customer")
		if err != nil {
			c.JSON(500, gin.H{"error": "Registration failed. Email might already be in use."})
			return
		}

		// 2. 🚀 THE REFINEMENT: Generate a token immediately
		// This uses your existing Login logic to create a JWT
		token, err := bookingSvc.Login(input.Email, input.Password)
		if err != nil {
			// If login fails, account is still created, but they must log in manually
			c.JSON(201, gin.H{
				"message": "Account created! Please log in to continue.",
				"user":    user,
			})
			return
		}

		// 3. Success Response
		c.JSON(201, gin.H{
			"message": "Welcome! 100 points have been added to your account.",
			"token":   token,
			"user": gin.H{
				"id":     user.ID,
				"name":   user.Name,
				"email":  user.Email,
				"points": user.Points, // Should show 100
			},
		})
	}
}

func HandleUpdateEvent(bookingSvc *service.BookingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		idParam := c.Param("id")
		var eventID uint
		if _, err := fmt.Sscanf(idParam, "%d", &eventID); err != nil {
			c.JSON(400, gin.H{"error": "Invalid Event ID"})
			return
		}

		var req domain.UpdateEventRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		if err := bookingSvc.UpdateEvent(eventID, req); err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		// Log the action for security
		// userID := c.MustGet("userID").(uint)
		// (Assuming you expose a method to record logs, or you can skip this for now)

		c.JSON(200, gin.H{"message": "Event updated successfully"})
	}
}

func HandleGetEventDetails(repo AdminRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		idParam := c.Param("id")
		var eventID uint
		if _, err := fmt.Sscanf(idParam, "%d", &eventID); err != nil {
			c.JSON(400, gin.H{"error": "Invalid Event ID"})
			return
		}

		details, err := repo.GetEventDetails(eventID)
		if err != nil {
			c.JSON(404, gin.H{"error": "Event not found"})
			return
		}

		c.JSON(200, details)
	}
}

func HandleCreateCoupon(repo AdminRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		var coupon domain.Coupon
		if err := c.ShouldBindJSON(&coupon); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		// Ensure default values
		if coupon.UsageLimit == 0 {
			coupon.UsageLimit = 100 // Default limit if not set
		}

		if err := repo.CreateCoupon(&coupon); err != nil {
			c.JSON(500, gin.H{"error": "Failed to create coupon"})
			return
		}
		c.JSON(201, gin.H{"message": "Coupon created!"})
	}
}

// 2. List Coupons
func HandleListCoupons(repo AdminRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		coupons, err := repo.GetAllCoupons()
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to fetch coupons"})
			return
		}
		c.JSON(200, coupons)
	}
}

// 4. Delete Coupon
func HandleDeleteCoupon(repo AdminRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := repo.DeleteCoupon(id); err != nil {
			c.JSON(500, gin.H{"error": "Delete failed"})
			return
		}
		c.JSON(200, gin.H{"message": "Coupon deleted"})
	}
}

func HandleGetCoupon(repo AdminRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		coupon, err := repo.GetCouponByID(id)
		if err != nil {
			c.JSON(404, gin.H{"error": "Coupon not found"})
			return
		}
		c.JSON(200, coupon)
	}
}

// Save the edited coupon
func HandleUpdateCoupon(repo AdminRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var input domain.Coupon
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		if err := repo.UpdateCoupon(id, input); err != nil {
			c.JSON(500, gin.H{"error": "Failed to update coupon"})
			return
		}
		c.JSON(200, gin.H{"message": "Coupon updated successfully"})
	}
}

func HandleListOrders(repo AdminRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		orders, err := repo.GetAllOrders()
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to fetch orders"})
			return
		}
		c.JSON(200, orders)
	}
}

func HandleGetAdminOrderDetails(repo AdminRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		order, err := repo.GetAdminOrderDetails(id)
		if err != nil {
			c.JSON(404, gin.H{"error": "Order not found"})
			return
		}
		c.JSON(200, order)
	}
}

func HandleUpdateUserRole(repo AdminRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var input struct {
			Role string `json:"role" binding:"required,oneof=admin agent customer"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(400, gin.H{"error": "Invalid role. Must be admin, agent, or customer."})
			return
		}

		// 1. Get requester role from JWT middleware (check if your middleware uses "role" or "userRole")
		roleVal, exists := c.Get("user_role")
		if !exists {
			c.JSON(401, gin.H{"error": "Unauthorized"})
			return
		}
		requesterRole, _ := roleVal.(string)

		// 2. Fetch the target user to check their current role
		targetUser, err := repo.GetUserByID(id)
		if err != nil {
			c.JSON(404, gin.H{"error": "User not found"})
			return
		}

		// 3. Enforce Agent restrictions
		if requesterRole == "agent" {
			if targetUser.Role == "admin" {
				c.JSON(403, gin.H{"error": "Agents cannot modify admin accounts"})
				return
			}
			if input.Role != "agent" && input.Role != "customer" {
				c.JSON(403, gin.H{"error": "Agents can only promote to agent or demote to customer"})
				return
			}
		}

		if err := repo.UpdateUserRole(id, input.Role); err != nil {
			c.JSON(500, gin.H{"error": "Failed to update user role"})
			return
		}

		c.JSON(200, gin.H{"message": "User role updated successfully"})
	}
}

func HandleGetUserOrdersAdmin(repo AdminRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		orders, err := repo.GetUserOrdersAdmin(id)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to fetch order history"})
			return
		}
		c.JSON(200, orders)
	}
}

func HandleUploadEventBanner(repo AdminRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		idParam := c.Param("id")
		var eventID uint
		if _, err := fmt.Sscanf(idParam, "%d", &eventID); err != nil {
			c.JSON(400, gin.H{"error": "Invalid Event ID"})
			return
		}

		// 1. Grab the file from the "multipart/form-data" request
		// The string "banner" is the key we will use in Postman/Next.js
		file, err := c.FormFile("banner")
		if err != nil {
			c.JSON(400, gin.H{"error": "No file uploaded."})
			return
		}

		existingEvent, err := repo.GetEventDetails(eventID)
		if err == nil && existingEvent.BannerURL != "" {
			// The DB stores "/uploads/pic.jpg", but your computer needs "uploads/pic.jpg"
			oldFilePath := strings.TrimPrefix(existingEvent.BannerURL, "/")

			// Tell the operating system to delete the file!
			// We ignore the error here just in case the file was already deleted manually
			os.Remove(oldFilePath)
		}

		// 2. Generate a highly unique filename to prevent overwriting
		// e.g., "1_1710000000_my_cool_poster.jpg"
		filename := fmt.Sprintf("%d_%d_%s", eventID, time.Now().Unix(), file.Filename)
		savePath := filepath.Join("uploads", filename)

		// 4. Save the file to your computer's hard drive!
		if err := c.SaveUploadedFile(file, savePath); err != nil {
			c.JSON(500, gin.H{"error": "Failed to save file to server"})
			return
		}

		// 5. Update the Database with the URL string
		// We add a leading slash so the frontend knows it's an absolute path
		bannerURL := "/uploads/" + filename

		if err := repo.UpdateEventBanner(eventID, bannerURL); err != nil {
			c.JSON(500, gin.H{"error": "File saved, but failed to update database"})
			return
		}

		c.JSON(200, gin.H{
			"message":    "Banner uploaded successfully!",
			"banner_url": bannerURL,
		})
	}
}

func HandleUploadEventGallery(repo AdminRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		idParam := c.Param("id")
		var eventID uint
		if _, err := fmt.Sscanf(idParam, "%d", &eventID); err != nil {
			c.JSON(400, gin.H{"error": "Invalid Event ID"})
			return
		}

		// 1. Parse the incoming multi-part form
		form, err := c.MultipartForm()
		if err != nil {
			c.JSON(400, gin.H{"error": "Failed to parse form data"})
			return
		}

		// 2. Grab the array of files attached to the "gallery" key
		files := form.File["gallery"]
		if len(files) == 0 {
			c.JSON(400, gin.H{"error": "No files uploaded under the 'gallery' key"})
			return
		}

		var uploadedURLs []string

		// 3. Loop through every single file they uploaded
		for _, file := range files {
			// Generate a unique filename: eventID_timestamp_originalName
			filename := fmt.Sprintf("%d_%d_%s", eventID, time.Now().UnixNano(), file.Filename)
			savePath := filepath.Join("uploads", filename)

			// Save to computer hard drive
			if err := c.SaveUploadedFile(file, savePath); err != nil {
				// If one fails, we log it but keep trying the others
				fmt.Println("Failed to save file:", err)
				continue
			}

			// Save the URL to the PostgreSQL database
			imageURL := "/uploads/" + filename
			if err := repo.AddEventGalleryImage(eventID, imageURL); err != nil {
				fmt.Println("Failed to save to DB:", err)
				continue
			}

			// Keep track of successes to send back to the frontend
			uploadedURLs = append(uploadedURLs, imageURL)
		}

		c.JSON(200, gin.H{
			"message": fmt.Sprintf("Successfully uploaded %d images", len(uploadedURLs)),
			"urls":    uploadedURLs,
		})
	}
}
