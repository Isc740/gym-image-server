package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ImageMetadata struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Filename     string             `bson:"filename" json:"filename" validate:"required"`
	ContentType  string             `bson:"content_type" json:"content_type" validate:"required"`
	Size         int64              `bson:"size" json:"size"`
	ImageID      string             `bson:"image_id" json:"image_id"`
	ImageType    string             `bson:"image_type" json:"image_type" validate:"required,oneof=ejercicios logos misc"`
	CreatedAt    time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at" json:"updated_at"`
	GridFSFileID primitive.ObjectID `bson:"gridfs_file_id,omitempty" json:"gridfs_file_id,omitempty"`
	Data         []byte             `bson:"data,omitempty" json:"-"`
}

type ImageResponse struct {
	ID        string    `json:"id"`
	Filename  string    `json:"filename"`
	ImageType string    `json:"image_type"`
	URL       string    `json:"url"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
