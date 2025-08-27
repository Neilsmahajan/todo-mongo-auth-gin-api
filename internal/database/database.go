package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/joho/godotenv/autoload"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Service interface {
	Health() map[string]string
	SaveOrUpdateUserInDB(map[string]any) error
}

type service struct {
	db *mongo.Client
}

type User struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	Email     string             `bson:"email" json:"email"`
	Name      string             `bson:"name" json:"name"`
	GoogleID  string             `bson:"google_id" json:"google_id"`
	CreatedAt int64              `bson:"created_at" json:"created_at"`
	UpdatedAt int64              `bson:"updated_at" json:"updated_at"`
}

var (
	host = os.Getenv("BLUEPRINT_DB_HOST")
	port = os.Getenv("BLUEPRINT_DB_PORT")
	//database = os.Getenv("BLUEPRINT_DB_DATABASE")
)

func New() Service {
	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(fmt.Sprintf("mongodb://%s:%s", host, port)))

	if err != nil {
		log.Fatal(err)

	}
	return &service{
		db: client,
	}
}

func (s *service) Health() map[string]string {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	err := s.db.Ping(ctx, nil)
	if err != nil {
		log.Fatalf("db down: %v", err)
	}

	return map[string]string{
		"message": "It's healthy",
	}
}

func (s *service) SaveOrUpdateUserInDB(googleUser map[string]any) error {
	collection := s.db.Database("mongodb://localhost:27017/test").Collection("users")
	var user User
	filter := bson.M{"email": googleUser["email"].(string)}
	err := collection.FindOne(context.Background(), filter).Decode(&user)
	if err == mongo.ErrNoDocuments {
		// User doesn't exist so add a new one
		newUser := User{
			Email: googleUser["email"].(string),
			Name: googleUser["name"].(string),
			GoogleID: googleUser["id"].(string),
			CreatedAt: time.Now().Unix(),
			UpdatedAt: time.Now().Unix(),
		}
		if _, err = collection.InsertOne(context.Background(), newUser); err != nil {
			return fmt.Errorf("could not save user to database")
		}
		user = newUser
	} else if err != nil {
		return fmt.Errorf("database error: %v", err)
	} else {
		// User exists
		update := bson.M{"$set": bson.M{"updated_at": time.Now().Unix()}}
		if _, err := collection.UpdateOne(context.Background(), filter, update); err != nil {
			return fmt.Errorf("failed to update user last login: %v", err)
		}
	}
	return nil
}
