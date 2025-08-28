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
	GetUserByEmail(string) (*User, error)
	SaveOrUpdateUserInDB(map[string]any) error
	AddATaskInDB(*Task) error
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

type Task struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	Description string             `bson:"description,omitempty" json:"description,omitempty"`
	Completed   bool               `bson:"completed" json:"completed"`
	UserEmail   string             `bson:"email" json:"email"`
	CreatedAt   int64              `bson:"created_at" json:"created_at"`
	UpdatedAt   int64              `bson:"updated_at" json:"updated_at"`
}

var (
	host     = os.Getenv("BLUEPRINT_DB_HOST")
	port     = os.Getenv("BLUEPRINT_DB_PORT")
	username = os.Getenv("BLUEPRINT_DB_USERNAME")
	password = os.Getenv("BLUEPRINT_DB_ROOT_PASSWORD")
	//database = os.Getenv("BLUEPRINT_DB_DATABASE")
)

func New() Service {
	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(fmt.Sprintf("mongodb://%s:%s@%s:%s", username, password, host, port)))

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
	collection := s.db.Database("test").Collection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{"email": googleUser["email"].(string)}

	// Use $set to update fields and create the document if it doesn't exist (upsert)
	update := bson.M{
		"$set": bson.M{
			"name":       googleUser["name"].(string),
			"google_id":  googleUser["id"].(string),
			"updated_at": time.Now().Unix(),
		},
		// $setOnInsert is used to set the 'createdAt' field only on document insertion
		"$setOnInsert": bson.M{
			"created_at": time.Now().Unix(),
		},
	}

	// Set the upsert option to true
	opts := options.Update().SetUpsert(true)

	_, err := collection.UpdateOne(ctx, filter, update, opts)
	if err != nil {
		return fmt.Errorf("failed to save or update user: %w", err)
	}

	return nil
}

func (s *service) GetUserByEmail(userEmail string) (*User, error) {
	collection := s.db.Database("test").Collection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{"email": userEmail}
	var user User
	if err := collection.FindOne(ctx, filter).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to find user by email: %w", err)
	}
	return &user, nil
}

func (s *service) AddATaskInDB(newTask *Task) error {
	collection := s.db.Database("test").Collection("tasks")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := collection.InsertOne(ctx, newTask)
	if err != nil {
		return fmt.Errorf("failed to insert task: %w", err)
	}

	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		newTask.ID = oid
	}
	return nil
}
