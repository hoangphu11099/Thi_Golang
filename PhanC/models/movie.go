package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Movie struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Title       string        `bson:"title" json:"title"`
	Age         int           `bson:"age" json:"age"` // T13, T16, T18
	Duration    int           `bson:"duration" json:"duration"`
	Showtime    time.Time     `bson:"showtime" json:"showtime"`
	TotalSeats  int           `bson:"totalSeats" json:"totalSeats"`
	BookedSeats int           `bson:"bookedSeats" json:"bookedSeats"`
}
