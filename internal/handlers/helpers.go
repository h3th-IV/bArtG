package handlers

import (
	"strconv"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func parseObjectID(id string) (primitive.ObjectID, error) {
	return primitive.ObjectIDFromHex(id)
}

func parseLimit(c string, defaultVal int64) int64 {
	if c == "" {
		return defaultVal
	}
	v, err := strconv.ParseInt(c, 10, 64)
	if err != nil || v <= 0 {
		return defaultVal
	}
	return v
}
