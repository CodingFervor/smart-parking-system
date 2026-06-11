package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/CodingFervor/smart-parking-system/internal/database"
)

func main() {
	r := gin.Default()
	r.Use(CORS())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now().Format(time.RFC3339)})
	})

	api := r.Group("/api/v1")
	{
		api.POST("/auth/login", Login)
		api.POST("/auth/register", Register)

		auth := api.Group("/")
		auth.Use(AuthMiddleware())
		{
			// Parking lots
			auth.GET("/parking-lots", ListParkingLots)
			auth.POST("/parking-lots", CreateParkingLot)
			auth.GET("/parking-lots/:id", GetParkingLot)
			auth.PUT("/parking-lots/:id", UpdateParkingLot)

			// Zones & Spaces
			auth.GET("/parking-lots/:id/zones", ListZones)
			auth.POST("/zones", CreateZone)
			auth.GET("/spaces/available", GetAvailableSpaces)
			auth.GET("/spaces/:id", GetSpace)
			auth.PUT("/spaces/:id/status", UpdateSpaceStatus)

			// Entry/Exit
			auth.POST("/entries", VehicleEntry)
			auth.PUT("/entries/:id", VehicleExit)
			auth.GET("/entries", ListEntries)
			auth.GET("/entries/active", ListActiveEntries)

			// Payments
			auth.POST("/payments", ProcessPayment)
			auth.GET("/payments", ListPayments)
			auth.GET("/payments/:id", GetPayment)
			auth.POST("/payments/calculate", CalculateFee)

			// Passes (monthly/seasonal)
			auth.GET("/passes", ListPasses)
			auth.POST("/passes", CreatePass)
			auth.PUT("/passes/:id", RenewPass)
			auth.DELETE("/passes/:id", CancelPass)

			// Reservations
			auth.GET("/reservations", ListReservations)
			auth.POST("/reservations", CreateReservation)
			auth.PUT("/reservations/:id/cancel", CancelReservation)

			// Violations
			auth.GET("/violations", ListViolations)
			auth.POST("/violations", CreateViolation)
			auth.PUT("/violations/:id", HandleViolation)

			// IoT Devices
			auth.GET("/devices", ListDevices)
			auth.POST("/devices", RegisterDevice)
			auth.PUT("/devices/:id/status", UpdateDeviceStatus)
			auth.GET("/devices/:id/heartbeat", DeviceHeartbeat)

			// Reports
			auth.GET("/dashboard", DashboardOverview)
			auth.GET("/reports/revenue", RevenueReport)
			auth.GET("/reports/occupancy", OccupancyReport)
			auth.GET("/reports/peak-hours", PeakHoursReport)
		}
	}

	log.Println("Smart Parking System server starting on :8080")
	if err := addr := ":" + strconv.Itoa(8080)
	srv := &http.Server{Addr: addr, Handler: r}
	go func() {
		logger.Info("server listening", "port", 8080)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("forced shutdown", "error", err)
	}
	logger.Info("server exited"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,PATCH,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("Authorization") == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Next()
	}
}

func Login(c *gin.Context)    { c.JSON(http.StatusOK, gin.H{"message": "login"}) }
func Register(c *gin.Context) { c.JSON(http.StatusCreated, gin.H{"message": "registered"}) }

func ListParkingLots(c *gin.Context)   { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func CreateParkingLot(c *gin.Context)  { c.JSON(http.StatusCreated, gin.H{"message": "parking lot created"}) }
func GetParkingLot(c *gin.Context)     { c.JSON(http.StatusOK, gin.H{"data": gin.H{}}) }
func UpdateParkingLot(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"message": "parking lot updated"}) }

func ListZones(c *gin.Context)         { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func CreateZone(c *gin.Context)        { c.JSON(http.StatusCreated, gin.H{"message": "zone created"}) }
func GetAvailableSpaces(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func GetSpace(c *gin.Context)          { c.JSON(http.StatusOK, gin.H{"data": gin.H{}}) }
func UpdateSpaceStatus(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"message": "space status updated"}) }

func VehicleEntry(c *gin.Context)      { c.JSON(http.StatusCreated, gin.H{"message": "vehicle entered"}) }
func VehicleExit(c *gin.Context)       { c.JSON(http.StatusOK, gin.H{"message": "vehicle exited"}) }
func ListEntries(c *gin.Context)       { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func ListActiveEntries(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }

func ProcessPayment(c *gin.Context)    { c.JSON(http.StatusCreated, gin.H{"message": "payment processed"}) }
func ListPayments(c *gin.Context)      { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func GetPayment(c *gin.Context)        { c.JSON(http.StatusOK, gin.H{"data": gin.H{}}) }
func CalculateFee(c *gin.Context)      { c.JSON(http.StatusOK, gin.H{"data": gin.H{"fee": 0}}) }

func ListPasses(c *gin.Context)        { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func CreatePass(c *gin.Context)        { c.JSON(http.StatusCreated, gin.H{"message": "pass created"}) }
func RenewPass(c *gin.Context)         { c.JSON(http.StatusOK, gin.H{"message": "pass renewed"}) }
func CancelPass(c *gin.Context)        { c.JSON(http.StatusOK, gin.H{"message": "pass cancelled"}) }

func ListReservations(c *gin.Context)     { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func CreateReservation(c *gin.Context)    { c.JSON(http.StatusCreated, gin.H{"message": "reservation created"}) }
func CancelReservation(c *gin.Context)    { c.JSON(http.StatusOK, gin.H{"message": "reservation cancelled"}) }

func ListViolations(c *gin.Context)    { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func CreateViolation(c *gin.Context)   { c.JSON(http.StatusCreated, gin.H{"message": "violation created"}) }
func HandleViolation(c *gin.Context)   { c.JSON(http.StatusOK, gin.H{"message": "violation handled"}) }

func ListDevices(c *gin.Context)       { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func RegisterDevice(c *gin.Context)    { c.JSON(http.StatusCreated, gin.H{"message": "device registered"}) }
func UpdateDeviceStatus(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"message": "device status updated"}) }
func DeviceHeartbeat(c *gin.Context)   { c.JSON(http.StatusOK, gin.H{"message": "heartbeat received"}) }

func DashboardOverview(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"data": gin.H{}}) }
func RevenueReport(c *gin.Context)     { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func OccupancyReport(c *gin.Context)   { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func PeakHoursReport(c *gin.Context)   { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
