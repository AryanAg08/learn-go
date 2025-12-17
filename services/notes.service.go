package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/AryanAg08/Simplified-Splitwise/cache"
	"github.com/AryanAg08/Simplified-Splitwise/db"
	"github.com/AryanAg08/Simplified-Splitwise/models"
	"go.mongodb.org/mongo-driver/bson"
)

type NotesService struct{}

// type Note struct {
// 	Id   int
// 	Name string
// }

// var Notes = []Note{}

// func (n *NotesService) GetNotesService() []Note {
// 	// return "Get request Notes"
// 	data := Notes

// 	return data
// }

func (n *NotesService) GetNotesService() ([]models.Note, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := db.NotesCollection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	var notes []models.Note
	if err := cursor.All(ctx, &notes); err != nil {
		// unable to fetch
		return nil, err
	}

	return notes, nil
}

func (n *NotesService) GetNotesServiceAsId(Id int) (*models.Note, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var note models.Note

	err := db.NotesCollection.
		FindOne(ctx, bson.M{"id": Id}).
		Decode(&note)

	if err != nil {
		return nil, err
	}

	return &note, nil

}

func (n *NotesService) CreateNotesService(id int, name string) error {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	note := models.Note{
		ID:   id,
		Name: name,
	}

	//  Insert into MongoDB
	_, err := db.NotesCollection.InsertOne(ctx, note)
	if err != nil {
		return err
	}

	// Cache

	noteJSON, err := json.Marshal(note)
	if err != nil {
		// log but don't fail request
		fmt.Println("Redis marshal error:", err)
		return nil
	}

	err = cache.RedisClient.Set(
		cache.Ctx,
		"note:recent",
		noteJSON,
		60*time.Second,
	).Err()

	if err != nil {
		fmt.Println("Redis set error:", err)
	}

	cache.RedisClient.Del(cache.Ctx, "notes:all")

	return nil
}
