package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"cinema-services/models"
)

// POST /api/movies (Admin only)
func CreateMovie(db *mongo.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		var movie models.Movie
		if err := c.ShouldBindJSON(&movie); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Kiểm tra dữ liệu bắt buộc
		if movie.Title == "" || movie.TotalSeats <= 0 || movie.Duration <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Title, totalSeats and duration are required"})
			return
		}

		movie.ID = bson.NewObjectID()
		movie.BookedSeats = 0
		if movie.Showtime.IsZero() {
			movie.Showtime = time.Now().Add(24 * time.Hour) // Mặc định là ngày mai nếu không cung cấp
		}

		_, err := db.Collection("movies").InsertOne(c, movie)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create movie"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "Movie created successfully",
			"movie":   movie,
		})
	}
}

// GET /api/movies (Public)
func GetMovies(db *mongo.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		cursor, err := db.Collection("movies").Find(c, bson.M{})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch movies"})
			return
		}
		defer cursor.Close(c)

		var movies []models.Movie
		if err := cursor.All(c, &movies); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, movies)
	}
}

// GET /api/movies/:id
func GetMovieByID(db *mongo.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		objID, err := bson.ObjectIDFromHex(id)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid movie ID"})
			return
		}

		var movie models.Movie
		err = db.Collection("movies").FindOne(c, bson.M{"_id": objID}).Decode(&movie)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Movie not found"})
			return
		}

		c.JSON(http.StatusOK, movie)
	}
}

// UpdateMovie - PUT /api/movies/:id (Admin only)
func UpdateMovie(db *mongo.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		objID, err := bson.ObjectIDFromHex(id)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid movie ID"})
			return
		}

		var updateData struct {
			Title      string    `json:"title"`
			Age        int       `json:"age"`
			Duration   int       `json:"duration"`
			Showtime   time.Time `json:"showtime"`
			TotalSeats int       `json:"totalSeats"`
		}

		if err := c.ShouldBindJSON(&updateData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		update := bson.M{}
		if updateData.Title != "" {
			update["title"] = updateData.Title
		}
		if updateData.Age != 0 {
			update["age"] = updateData.Age
		}
		if updateData.Duration != 0 {
			update["duration"] = updateData.Duration
		}
		if !updateData.Showtime.IsZero() {
			update["showtime"] = updateData.Showtime
		}
		if updateData.TotalSeats != 0 {
			update["totalSeats"] = updateData.TotalSeats
		}

		result, err := db.Collection("movies").UpdateOne(c,
			bson.M{"_id": objID},
			bson.M{"$set": update},
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update movie"})
			return
		}

		if result.MatchedCount == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Movie not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Movie updated successfully"})
	}
}

// DeleteMovie - DELETE /api/movies/:id (Admin only)
func DeleteMovie(db *mongo.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		objID, err := bson.ObjectIDFromHex(id)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid movie ID"})
			return
		}

		// Kiểm tra xem phim có vé nào chưa (tùy chọn nhưng nên có)
		count, err := db.Collection("tickets").CountDocuments(c, bson.M{"movieId": objID})
		if err == nil && count > 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot delete movie that has tickets booked"})
			return
		}

		result, err := db.Collection("movies").DeleteOne(c, bson.M{"_id": objID})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete movie"})
			return
		}

		if result.DeletedCount == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Movie not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Movie deleted successfully"})
	}
}
