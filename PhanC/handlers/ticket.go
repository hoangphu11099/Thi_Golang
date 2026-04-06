package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"cinema-services/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// BookTicket - Đặt vé với kiểm tra tuổi + ghế trống
func BookTicket(db *mongo.Database) gin.HandlerFunc {
	return func(c *gin.Context) {

		userIDStr, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
			return
		}

		userID, err := bson.ObjectIDFromHex(userIDStr.(string))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}

		var req models.BookTicketRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		movieID, err := bson.ObjectIDFromHex(req.MovieID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid movie ID"})
			return
		}

		// 1. Lấy thông tin phim
		var movie models.Movie
		err = db.Collection("movies").FindOne(c, bson.M{"_id": movieID}).Decode(&movie)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Movie not found"})
			return
		}

		// 2. Lấy thông tin user để kiểm tra tuổi
		var user models.User
		err = db.Collection("users").FindOne(c, bson.M{"_id": userID}).Decode(&user)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
			return
		}

		// 3. Kiểm tra tuổi
		userAge := calculateAge(user.DateOfBirth)
		if userAge < movie.Age {
			c.JSON(http.StatusForbidden, gin.H{
				"error":    "You are not old enough to watch this movie",
				"required": movie.Age,
				"yourAge":  userAge,
			})
			return
		}

		// 4. Kiểm tra ghế còn trống
		if movie.BookedSeats >= movie.TotalSeats {
			c.JSON(http.StatusBadRequest, gin.H{"error": "This movie is fully booked"})
			return
		}

		// 5. Kiểm tra ghế đã có người ngồi chưa
		var existing models.Ticket
		err = db.Collection("tickets").FindOne(c, bson.M{
			"movieId":    movieID,
			"seatNumber": req.SeatNumber,
		}).Decode(&existing)

		if err == nil {
			c.JSON(http.StatusConflict, gin.H{"error": "This seat is already taken"})
			return
		}

		// 6. Tạo ticket và cập nhật số ghế đã đặt
		ticket := models.Ticket{
			ID:         bson.NewObjectID(),
			UserID:     userID,
			MovieID:    movieID,
			SeatNumber: strconv.Itoa(req.SeatNumber),
			CreatedAt:  time.Now(),
		}

		session, err := db.Client().StartSession()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}
		defer session.EndSession(c)

		err = mongo.WithSession(c, session, func(sc context.Context) error {
			_, err := db.Collection("tickets").InsertOne(sc, ticket)
			if err != nil {
				return err
			}

			_, err = db.Collection("movies").UpdateOne(sc,
				bson.M{"_id": movieID},
				bson.M{"$inc": bson.M{"bookedSeats": 1}},
			)
			return err
		})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to book ticket"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "Ticket booked successfully",
			"ticket":  ticket,
		})
	}
}

// Hàm tính tuổi
func calculateAge(dob string) int {
	layouts := []string{"2026-01-02", "02/01/2026", "2026/01/02"}
	for _, layout := range layouts {
		t, err := time.Parse(layout, dob)
		if err == nil {
			return time.Now().Year() - t.Year()
		}
	}
	return 0
}

// GetMyTickets - Xem vé của tôi
func GetMyTickets(db *mongo.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
			return
		}

		userID, _ := bson.ObjectIDFromHex(userIDStr.(string))

		cursor, err := db.Collection("tickets").Find(c, bson.M{"userId": userID})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch tickets"})
			return
		}
		defer cursor.Close(c)

		var tickets []models.Ticket
		if err := cursor.All(c, &tickets); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, tickets)
	}
}
