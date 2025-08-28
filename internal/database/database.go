package database

import (
	"context"
	"errors"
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
	GetAllTasksInDB(string) ([]*Task, error)
	AddATaskInDB(*Task) error
	GetATaskInDB(string, string) (*Task, error)
	UpdateTaskInDB(string, string, *Task) error
	DeleteATaskInDB(string, string) error
	UpdateTaskCompletion(string, string, bool) error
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

func (s *service) GetAllTasksInDB(userEmail string) ([]*Task, error) {
	collection := s.db.Database("test").Collection("tasks")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{"email": userEmail}
	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to find tasks: %w", err)
	}
	defer cursor.Close(ctx)

	var tasks []*Task
	if err := cursor.All(ctx, &tasks); err != nil {
		return nil, fmt.Errorf("failed to decode tasks: %w", err)
	}

	return tasks, nil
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

func (s *service) GetATaskInDB(id, userEmail string) (*Task, error) {
	collection := s.db.Database("test").Collection("tasks")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid task ID format: %w", err)
	}

	// This filter ensures the task ID matches AND it belongs to the current user.
	filter := bson.M{
		"_id":   objID,
		"email": userEmail,
	}

	var task Task
	err = collection.FindOne(ctx, filter).Decode(&task)
	if err != nil {
		// Distinguish between a task not found at all and a database error.
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil // Task not found or not owned by the user.
		}
		return nil, fmt.Errorf("failed to find task: %w", err)
	}

	return &task, nil
}

func (s *service) UpdateTaskInDB(id, userEmail string, updatedTask *Task) error {
	collection := s.db.Database("test").Collection("tasks")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid task ID format: %w", err)
	}

	filter := bson.M{
		"_id":   objID,
		"email": userEmail,
	}

	update := bson.M{
		"$set": bson.M{
			"description": updatedTask.Description,
			"updated_at":  time.Now().Unix(),
		},
	}

	// Use UpdateOne to prevent a task from being created if it doesn't exist.
	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	if result.ModifiedCount == 0 {
		return mongo.ErrNoDocuments // Indicates that no task was updated
	}

	return nil
}

func (s *service) DeleteATaskInDB(id, userEmail string) error {
	collection := s.db.Database("test").Collection("tasks")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid task ID format: %w", err)
	}

	filter := bson.M{
		"_id":   objID,
		"email": userEmail,
	}

	result, err := collection.DeleteOne(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	if result.DeletedCount == 0 {
		return mongo.ErrNoDocuments // Indicates that no task was deleted
	}

	return nil
}

func (s *service) UpdateTaskCompletion(id, userEmail string, completedStatus bool) error {
	collection := s.db.Database("test").Collection("tasks")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid task ID format: %w", err)
	}

	filter := bson.M{
		"_id":   objID,
		"email": userEmail,
	}

	update := bson.M{
		"$set": bson.M{
			"completed":  completedStatus,
			"updated_at": time.Now().Unix(),
		},
	}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update task completion status: %w", err)
	}

	if result.ModifiedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}
