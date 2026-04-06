package main

import (
	"cinema-services/config"
	"cinema-services/handlers"
	"cinema-services/middleware"
	"context"
	"github.com/gin-gonic/gin"
	"log"
)

func main() {
	// Load environment variables
	config.LoadEnv()

	// Kết nối MongoDB
	client, err := config.ConnectDB()
	if err != nil {
		log.Fatal("Cannot connect to MongoDB:", err)
	}
	defer client.Disconnect(context.Background())

	db := client.Database(config.GetEnv("DB_NAME"))

	r := gin.Default()

	auth := r.Group("/api/auth")
	{
		auth.POST("/register", handlers.Register(db))
		auth.POST("/login", handlers.Login(db))
	}

	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware())
	{

		movies := api.Group("/movies")
		{
			movies.GET("", handlers.GetMovies(db))        // Lấy danh sách phim
			movies.GET("/:id", handlers.GetMovieByID(db)) // Lấy chi tiết 1 phim

			adminMovies := movies.Group("")
			adminMovies.Use(middleware.AdminOnly())
			{
				adminMovies.POST("", handlers.CreateMovie(db))       // Thêm phim
				adminMovies.PUT("/:id", handlers.UpdateMovie(db))    // Sửa phim
				adminMovies.DELETE("/:id", handlers.DeleteMovie(db)) // Xóa phim
			}
		}

		tickets := api.Group("/tickets")
		{
			tickets.POST("", handlers.BookTicket(db))     // Đặt vé
			tickets.GET("/my", handlers.GetMyTickets(db)) // Xem vé của tôi

		}
	}

	port := config.GetEnv("PORT")
	if port == "" {
		port = "8080"
	}

	address := ":" + port

	log.Printf("Cinema API is running on http://localhost%s", address)
	log.Println("Available routes:")
	log.Println("   POST   /api/auth/register")
	log.Println("   POST   /api/auth/login")
	log.Println("   GET    /api/movies")
	log.Println("   GET    /api/movies/:id")
	log.Println("   POST   /api/movies          (Admin)")
	log.Println("   PUT    /api/movies/:id      (Admin)")
	log.Println("   DELETE /api/movies/:id      (Admin)")
	log.Println("   POST   /api/tickets")
	log.Println("   GET    /api/tickets/my")

	// Khởi động server
	if err := r.Run(address); err != nil {
		log.Fatal(" Failed to start server:", err)
	}
}
