package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Ticket struct {
	ID         bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID     bson.ObjectID `bson:"userId" json:"userId"`
	MovieID    bson.ObjectID `bson:"movieId" json:"movieId"`
	SeatNumber string        `bson:"seatNumber" json:"seatNumber"`
	CreatedAt  time.Time     `bson:"createdAt" json:"createdAt"`
}
type BookTicketRequest struct {
	MovieID    string `json:"movieId"`
	SeatNumber int    `json:"seatNumber"`
}
