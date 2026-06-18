package database

import (
	"context"
	"time"

	"github.com/christer/go-mongo-app/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func CreateUser(db *mongo.Database, user *models.User) (*models.User, error) {
	user.ID = primitive.NewObjectID()
	user.CreatedAt = time.Now()

	collection := db.Collection("users")
	_, err := collection.InsertOne(context.TODO(), user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func FindUserByEmail(db *mongo.Database, email string) (*models.User, error) {
	collection := db.Collection("users")
	user := &models.User{}

	err := collection.FindOne(context.TODO(), bson.M{"email": email}).Decode(user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return user, nil
}

func FindUserByID(db *mongo.Database, userID primitive.ObjectID) (*models.User, error) {
	collection := db.Collection("users")
	user := &models.User{}

	err := collection.FindOne(context.TODO(), bson.M{"_id": userID}).Decode(user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return user, nil
}
