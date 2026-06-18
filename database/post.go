package database

import (
	"context"
	"time"

	"github.com/christer/go-mongo-app/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func CreatePost(db *mongo.Database, post *models.Post) (*models.Post, error) {
	post.ID = primitive.NewObjectID()
	post.CreatedAt = time.Now()
	post.UpdatedAt = time.Now()

	collection := db.Collection("posts")
	_, err := collection.InsertOne(context.TODO(), post)
	if err != nil {
		return nil, err
	}

	return post, nil
}

func GetPostByID(db *mongo.Database, postID primitive.ObjectID) (*models.Post, error) {
	collection := db.Collection("posts")
	post := &models.Post{}

	err := collection.FindOne(context.TODO(), bson.M{"_id": postID}).Decode(post)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return post, nil
}

func GetAllPosts(db *mongo.Database, limit int64, skip int64) ([]models.Post, error) {
	collection := db.Collection("posts")
	opts := options.Find().SetSort(bson.M{"created_at": -1}).SetLimit(limit).SetSkip(skip)

	cursor, err := collection.Find(context.TODO(), bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var posts []models.Post
	if err := cursor.All(context.TODO(), &posts); err != nil {
		return nil, err
	}

	return posts, nil
}

func UpdatePost(db *mongo.Database, postID primitive.ObjectID, update *models.UpdatePostRequest) (*models.Post, error) {
	collection := db.Collection("posts")

	updateData := bson.M{
		"title":      update.Title,
		"content":    update.Content,
		"updated_at": time.Now(),
	}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	result := collection.FindOneAndUpdate(
		context.TODO(),
		bson.M{"_id": postID},
		bson.M{"$set": updateData},
		opts,
	)

	post := &models.Post{}
	err := result.Decode(post)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return post, nil
}

func DeletePost(db *mongo.Database, postID primitive.ObjectID) error {
	collection := db.Collection("posts")
	_, err := collection.DeleteOne(context.TODO(), bson.M{"_id": postID})
	return err
}
