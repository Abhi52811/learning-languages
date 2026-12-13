package notes

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// Repo => Data access layer for notes.

type Repo struct {
	coll *mongo.Collection
}

func NewRepo(db *mongo.Database) *Repo {
	return &Repo{
		coll: db.Collection("notes"),
	}
}

func (r *Repo) Create(note *Note) error {
	res, err := r.coll.InsertOne(context.Background(), note)
	if err != nil {
		return err
	}
	note.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *Repo) GetByID(id string) (*Note, error) {
	note := &Note{}
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	err = r.coll.FindOne(context.Background(), bson.M{"_id": objID}).Decode(note)
	if err != nil {
		return nil, err
	}
	return note, nil
}

func (r *Repo) Update(note *Note) error {
	update := bson.M{"$set": bson.M{
		"title":      note.Title,
		"content":    note.Content,
		"pinned":     note.Pinned,
		"updated_at": note.UpdatedAt,
	}}
	_, err := r.coll.UpdateOne(context.Background(), bson.M{"_id": note.ID}, update)
	return err
}

func (r *Repo) Delete(id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	_, err = r.coll.DeleteOne(context.Background(), bson.M{"_id": objID})
	return err
}

func (r *Repo) List() ([]*Note, error) {
	cursor, err := r.coll.Find(context.Background(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	notes := []*Note{}
	for cursor.Next(context.Background()) {
		note := &Note{}
		if err := cursor.Decode(note); err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return notes, nil
}
