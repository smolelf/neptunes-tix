package api

import (
	"fmt"
	"neptunes-tix/internal/domain"
	"neptunes-tix/internal/middleware"
	"neptunes-tix/internal/service"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// SetupRoutes wires up all the HTTP endpoints
func SetupRoutes(r *gin.Engine, rawRepo any, bookingSvc *service.BookingService) {

	adminRepo := rawRepo.(AdminRepo)
	repo := rawRepo.(domain.TicketRepository)

	r.Static("/uploads", "./uploads")

	// --- 🔓 PUBLIC ROUTES ---
	r.POST("/login", func(c *gin.Context) {
		var input struct {
			Email    string `json:"email" binding:"required"`
			Password string `json:"password" binding:"required"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		token, err := bookingSvc.Login(input.Email, input.Password)
		if err != nil {
			c.JSON(401, gin.H{"error": "Unauthorized"})
			return
		}
		c.JSON(200, gin.H{"token": token})
	})

	r.POST("/users", HandleUserRegistration(bookingSvc))

	r.GET("/marketplace", func(c *gin.Context) {
		search := c.Query("q")
		tickets, err := repo.GetMarketplace(search)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to load marketplace"})
			return
		}
		c.JSON(200, gin.H{"data": tickets})
	})

	// BILLING & CHECKOUT ROUTES
	// r.POST("/payments/webhook", func(c *gin.Context) {
	// 	orderID := c.PostForm("order_id")
	// 	isPaid := c.PostForm("paid") == "true"
	// 	if isPaid {
	// 		// Added fallback strings so it compiles
	// 		bookingSvc.FinalizePayment(orderID, "Webhook Callback", "SYSTEM")
	// 	}
	// 	c.Status(200)
	// })

	r.POST("/payments/webhook", func(c *gin.Context) {
		orderID := c.Query("order_id")
		billID := c.PostForm("id")
		isPaid := c.PostForm("paid") == "true"

		if isPaid && orderID != "" {
			if err := bookingSvc.FinalizePayment(orderID, "Billplz", billID); err != nil {
				fmt.Println("Webhook FinalizePayment error:", err)
			}
		}
		c.Status(200)
	})

	r.GET("/payments/complete", func(c *gin.Context) {
		isPaid := c.Query("billplz[paid]") == "true"
		orderID := c.Query("order_id")

		if isPaid {
			html := fmt.Sprintf(`
			<html>
				<body style="font-family:sans-serif;text-align:center;padding:50px;">
					<h1 style="color:#28a745;">Payment Received!</h1>
					<p>Order #%s has been paid.</p>
					<p>You can close this window and return to the Neptune's Tix app.</p>
				</body>
			</html>`, orderID)
			c.Data(200, "text/html; charset=utf-8", []byte(html))
			return
		}

		html := fmt.Sprintf(`
		<html>
			<body style="font-family:sans-serif;text-align:center;padding:50px;">
				<h1 style="color:#dc3545;">Payment Failed or Cancelled</h1>
				<p>Your payment for Order #%s was not completed.</p>
				<p>Please close this window and try again from your order details.</p>
			</body>
		</html>`, orderID)
		c.Data(200, "text/html; charset=utf-8", []byte(html))
	})

	// r.GET("/mock-billplz/:id", func(c *gin.Context) {
	// 	orderID := c.Param("id")
	// 	html := fmt.Sprintf(`
	//     <html>
	//         <body style="font-family: sans-serif; text-align: center; padding: 50px;">
	//             <h1>Mock Billplz Gateway</h1>
	//             <p>Order ID: <strong>%s</strong></p>
	//             <div style="margin-top: 20px;">
	//                 <form action="/mock-billplz/pay/%s" method="POST">
	//                     <select name="payment_method" style="padding: 10px; font-size: 16px; margin-bottom: 20px; border-radius: 5px;">
	//                         <option value="Maybank2u">FPX - Maybank2u</option>
	//                         <option value="CIMB Clicks">FPX - CIMB Clicks</option>
	//                         <option value="Touch 'n Go eWallet">Touch 'n Go eWallet</option>
	//                         <option value="Credit/Debit Card">Credit/Debit Card</option>
	//                     </select><br/>
	//                     <button type="submit" style="background: #28a745; color: white; padding: 15px 30px; border: none; border-radius: 5px; font-size: 18px; cursor: pointer;">
	//                         Simulate Successful Payment
	//                     </button>
	//                 </form>
	//                 <br/>
	//                 <a href="#" style="color: red;">Cancel Payment</a>
	//             </div>
	//         </body>
	//     </html>
	// `, orderID, orderID)
	// 	c.Data(200, "text/html; charset=utf-8", []byte(html))
	// })

	// r.POST("/mock-billplz/pay/:id", func(c *gin.Context) {
	// 	orderID := c.Param("id")
	// 	method := c.PostForm("payment_method")

	// 	// Generate a random 8-digit mock invoice number
	// 	invoiceRef := fmt.Sprintf("BPZ-%d", time.Now().UnixMilli()%100000000)

	// 	err := bookingSvc.FinalizePayment(orderID, method, invoiceRef)
	// 	if err != nil {
	// 		c.JSON(500, gin.H{"error": err.Error()})
	// 		return
	// 	}
	// 	c.Writer.Write([]byte(fmt.Sprintf("<h1>Payment Successful!</h1><p>Method: %s</p><p>Ref: %s</p><p>You can close this window and return to the app.</p>", method, invoiceRef)))
	// })

	r.GET("/events/:id", func(c *gin.Context) {
		idParam := c.Param("id")
		var eventID uint
		fmt.Sscanf(idParam, "%d", &eventID)

		// We can reuse the exact same database query your Admin portal uses!
		eventDetails, err := adminRepo.GetEventDetails(eventID)
		if err != nil {
			c.JSON(404, gin.H{"error": "Event not found"})
			return
		}
		c.JSON(200, eventDetails)
	})

	//BILLPLZ SIGNATURE ADD

	// r.POST("/payments/webhook", func(c *gin.Context) {
	// 	// 1. Parse all form data into a map
	// 	c.Request.ParseForm()
	// 	params := make(map[string]string)
	// 	for key, values := range c.Request.PostForm {
	// 		if len(values) > 0 {
	// 			params[key] = values[0]
	// 		}
	// 	}

	// 	// 2. Validate the signature using your X-Signature Key (from .env)
	// 	xSignKey := os.Getenv("BILLPLZ_X_SIGNATURE_KEY")
	// 	if !VerifyBillplzSignature(params, xSignKey) {
	// 		c.JSON(401, gin.H{"error": "Invalid signature. Request rejected."})
	// 		return
	// 	}

	// 	// 3. Process the payment if validation passes
	// 	orderID := params["id"] // Billplz uses 'id' for the bill ID
	// 	isPaid := params["paid"] == "true"

	// 	if isPaid {
	// 		// You would extract actual method/ref from Billplz params
	// 		method := params["payment_method"]
	// 		ref := params["id"]

	// 		err := bookingSvc.FinalizePayment(orderID, method, ref)
	// 		if err != nil {
	// 			c.JSON(500, gin.H{"error": "Failed to finalize order"})
	// 			return
	// 		}
	// 	}

	// 	c.Status(200)
	// })

	// --- 🛡️ AUTHENTICATED USER ROUTES ---
	userAuth := r.Group("/")
	userAuth.Use(middleware.AuthRequired())
	{
		userAuth.GET("/my-orders", func(c *gin.Context) {
			userID := c.MustGet("userID").(uint)
			orders, err := repo.GetUserOrders(userID)
			if err != nil {
				c.JSON(500, gin.H{"error": "Failed to fetch orders"})
				return
			}
			c.JSON(200, orders)
		})

		userAuth.GET("/orders/:id", func(c *gin.Context) {
			id := c.Param("id")
			userID := c.MustGet("userID").(uint)
			order, err := repo.GetOrderWithTickets(id, userID)
			if err != nil {
				c.JSON(404, gin.H{"error": "Order not found"})
				return
			}
			c.JSON(200, order)
		})

		userAuth.GET("/my-tickets", func(c *gin.Context) {
			userID := c.MustGet("userID").(uint)
			tickets, err := repo.GetUserTickets(userID)
			if err != nil {
				c.JSON(500, gin.H{"error": "Could not retrieve tickets"})
				return
			}
			c.JSON(200, tickets)
		})

		userAuth.PUT("/my-profile", func(c *gin.Context) {
			userID := c.MustGet("userID").(uint)

			// Grab standard text fields from the FormData
			name := c.PostForm("name")
			email := c.PostForm("email")
			password := c.PostForm("password")

			var avatarURL string

			// Handle the physical file upload
			file, err := c.FormFile("avatar_file")
			if err == nil {
				// Create an avatars directory if it doesn't exist
				os.MkdirAll("./uploads/avatars", os.ModePerm)

				// Generate a clean, unique filename (e.g., "1_1710000000.jpg")
				ext := filepath.Ext(file.Filename)
				filename := fmt.Sprintf("%d_%d%s", userID, time.Now().Unix(), ext)
				savePath := fmt.Sprintf("./uploads/avatars/%s", filename)

				if err := c.SaveUploadedFile(file, savePath); err == nil {
					// This is the URL we save to the database!
					avatarURL = fmt.Sprintf("/uploads/avatars/%s", filename)
				}
			}

			// Pass everything to your service
			if err := bookingSvc.UpdateOwnProfile(userID, name, email, password, avatarURL); err != nil {
				c.JSON(500, gin.H{"error": "Update failed"})
				return
			}

			c.JSON(200, gin.H{
				"message":    "Profile updated successfully!",
				"avatar_url": avatarURL,
			})
		})

		userAuth.GET("/users/me", func(c *gin.Context) {
			userID := c.MustGet("userID").(uint)
			user, err := repo.GetUserByID(fmt.Sprintf("%d", userID))
			if err != nil {
				c.JSON(404, gin.H{"error": "User not found"})
				return
			}
			c.JSON(200, user)
		})

		userAuth.GET("/users/me/points", func(c *gin.Context) {
			userID := c.MustGet("userID").(uint)
			history, err := repo.GetPointHistory(userID)
			if err != nil {
				c.JSON(500, gin.H{"error": "Failed to load history"})
				return
			}
			c.JSON(200, history)
		})

		// 🚀 THE MAGIC: Routing to the newly created, multi-item handler
		userAuth.POST("/checkout", HandleCheckout(bookingSvc))

		userAuth.GET("/orders/:id/status", func(c *gin.Context) {
			id := c.Param("id")
			userID := c.MustGet("userID").(uint)
			order, err := repo.GetOrderWithTickets(id, userID)
			if err != nil {
				c.JSON(404, gin.H{"error": "Order not found"})
				return
			}
			c.JSON(200, gin.H{
				"id":            order.ID,
				"status":        order.Status,
				"total":         order.TotalAmount,
				"points_earned": order.PointsEarned,
			})
		})

		userAuth.POST("/coupons/validate", func(c *gin.Context) {
			var req struct {
				Code    string `json:"code" binding:"required"`
				EventID uint   `json:"event_id" binding:"required"`
			}
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(400, gin.H{"error": err.Error()})
				return
			}

			// 1. Check if coupon exists, is active, and hasn't expired
			coupon, err := repo.GetValidCoupon(req.Code)
			if err != nil {
				c.JSON(400, gin.H{"error": err.Error()})
				return
			}

			// 2. Check if coupon is restricted to a specific event
			if coupon.EventID != nil && *coupon.EventID != req.EventID {
				c.JSON(400, gin.H{"error": "This promo code is not valid for this event"})
				return
			}

			// 3. Return the discount details to the frontend
			c.JSON(200, gin.H{
				"id":            coupon.ID,
				"code":          coupon.Code,
				"discount":      coupon.Discount,
				"discount_type": coupon.DiscountType,
			})
		})
	}

	// --- 👮 ADMINISTRATIVE & AGENT ROUTES ---
	adminAuth := r.Group("/")
	adminAuth.Use(middleware.AuthRequired())
	{
		adminAuth.GET("/admin/stats", middleware.RolesRequired("agent", "admin"), HandleAdminStats(adminRepo))
		adminAuth.PATCH("/tickets/:id/checkin", middleware.RolesRequired("agent", "admin"), HandleTicketCheckin(bookingSvc))
		adminAuth.GET("/agent/search-customer", middleware.RolesRequired("agent", "admin"), HandleSearchCustomer(adminRepo))
		adminAuth.GET("/admin/tickets/lookup", middleware.RolesRequired("agent", "admin"), HandleTicketLookup(adminRepo))
		adminAuth.POST("/admin/tickets/bulk-checkin", middleware.RolesRequired("agent", "admin"), HandleBulkCheckin(adminRepo))
		adminAuth.GET("/admin/orders", middleware.RolesRequired("agent", "admin"), HandleListOrders(adminRepo))
		adminAuth.GET("/admin/orders/:id", middleware.RolesRequired("agent", "admin"), HandleGetAdminOrderDetails(adminRepo))
		adminAuth.GET("/admin/users/:id/orders", middleware.RolesRequired("agent", "admin"), HandleGetUserOrdersAdmin(adminRepo))

		// Read-only coupons for Agents + Admins
		adminAuth.GET("/admin/coupons", middleware.RolesRequired("agent", "admin"), HandleListCoupons(adminRepo))
		adminAuth.GET("/admin/coupons/:id", middleware.RolesRequired("agent", "admin"), HandleGetCoupon(adminRepo))

		// Role updates (HandleUpdateUserRole enforces agent restrictions)
		adminAuth.PUT("/admin/users/:id/role", middleware.RolesRequired("agent", "admin"), HandleUpdateUserRole(adminRepo))

		// Admin Only Routes
		adminOnly := adminAuth.Group("/")
		adminOnly.Use(middleware.AdminOnly())
		{
			adminOnly.GET("/admin/tickets", func(c *gin.Context) {
				limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
				offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
				search := c.Query("q")
				category := c.Query("category")
				status := c.Query("status")
				tickets, total, err := bookingSvc.ListTickets(limit, offset, category, status == "available", search)
				if err != nil {
					c.JSON(500, gin.H{"error": "Failed to fetch tickets"})
					return
				}
				c.JSON(200, gin.H{"total": total, "data": tickets})
			})

			adminOnly.POST("/admin/events/create", HandleCreateEvent(bookingSvc))
			adminOnly.DELETE("/tickets/:id", HandleDeleteTicket(bookingSvc))
			adminOnly.GET("/admin/events/:id", HandleGetEventDetails(adminRepo))
			adminOnly.PUT("/admin/events/:id", HandleUpdateEvent(bookingSvc))
			adminOnly.POST("/admin/events/:id/banner", HandleUploadEventBanner(adminRepo))
			adminOnly.POST("/admin/events/:id/gallery", HandleUploadEventGallery(adminRepo))

			// Coupon write actions stay Admin-only
			adminOnly.POST("/admin/coupons", HandleCreateCoupon(adminRepo))
			adminOnly.PUT("/admin/coupons/:id", HandleUpdateCoupon(adminRepo))
			adminOnly.DELETE("/admin/coupons/:id", HandleDeleteCoupon(adminRepo))
		}
	}
}
