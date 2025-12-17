package models

type Note struct {
	// Id   primitive.ObjectID `bson:"_id,omitempty json:"id"`
	ID   int    `bson:"id" json:"id"`
	Name string `bson:"name" json:"name"`
}
