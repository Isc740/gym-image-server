package repository

import (
	"bytes"
	"context"
	"errors"
	"io"
	"time"

	"go.uber.org/zap"

	"github.com/Isc740/gym-image-server/internal/config"
	"github.com/Isc740/gym-image-server/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/gridfs"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

var ErrNotFound = errors.New("not found")

type ImageRepository interface {
	Save(ctx context.Context, meta *models.ImageMetadata, reader io.Reader) (*models.ImageMetadata, error)
	GetMetadata(ctx context.Context, id primitive.ObjectID) (*models.ImageMetadata, error)
	Download(ctx context.Context, meta *models.ImageMetadata) (io.ReadCloser, error)
	Delete(ctx context.Context, id primitive.ObjectID) error
	EnsureIndexes(ctx context.Context) error
}

type mongoRepo struct {
	client *mongo.Client
	db     *mongo.Database
	bucket *gridfs.Bucket
	cfg    *config.Config
	log    *zap.Logger
}

func NewMongoRepository(cfg *config.Config, logger *zap.Logger) (ImageRepository, error) {
	client, err := mongo.NewClient(options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := client.Connect(ctx); err != nil {
		return nil, err
	}
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return nil, err
	}
	db := client.Database(cfg.MongoDB)
	bucket, err := gridfs.NewBucket(
		db,
	)
	if err != nil {
		return nil, err
	}
	return &mongoRepo{
		client: client,
		db:     db,
		bucket: bucket,
		cfg:    cfg,
		log:    logger,
	}, nil
}

func (m *mongoRepo) EnsureIndexes(ctx context.Context) error {
	idx := m.db.Collection("images").Indexes()
	_, err := idx.CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "image_id", Value: 1}, {Key: "image_type", Value: 1}},
	})
	return err
}

func (m *mongoRepo) Save(ctx context.Context, meta *models.ImageMetadata, reader io.Reader) (*models.ImageMetadata, error) {
	meta.ID = primitive.NewObjectID()

	var buf bytes.Buffer
	n, err := io.Copy(&buf, reader)
	if err != nil {
		return nil, err
	}

	meta.Size = n
	now := time.Now().UTC()
	meta.CreatedAt = now
	meta.UpdatedAt = now

	const threshold = 16 << 20 // 16 MB

	coll := m.db.Collection("images")

	if n > threshold {
		uploadStream, err := m.bucket.OpenUploadStreamWithID(meta.ID, meta.Filename)
		if err != nil {
			return nil, err
		}
		defer uploadStream.Close()

		if _, err := uploadStream.Write(buf.Bytes()); err != nil {
			return nil, err
		}

		meta.GridFSFileID = uploadStream.FileID.(primitive.ObjectID)
		if _, err := coll.InsertOne(ctx, meta); err != nil {
			return nil, err
		}
		return meta, nil
	}

	meta.Data = buf.Bytes()
	if _, err := coll.InsertOne(ctx, meta); err != nil {
		return nil, err
	}
	return meta, nil
}

func (m *mongoRepo) GetMetadata(ctx context.Context, id primitive.ObjectID) (*models.ImageMetadata, error) {
	coll := m.db.Collection("images")
	var meta models.ImageMetadata
	if err := coll.FindOne(ctx, bson.M{"_id": id}).Decode(&meta); err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &meta, nil
}

func (m *mongoRepo) Download(ctx context.Context, meta *models.ImageMetadata) (io.ReadCloser, error) {
	if meta.GridFSFileID != primitive.NilObjectID {
		rd, err := m.bucket.OpenDownloadStream(meta.GridFSFileID)
		if err != nil {
			return nil, err
		}
		return rd, nil
	}
	return io.NopCloser(bytes.NewReader(meta.Data)), nil
}

func (m *mongoRepo) Delete(ctx context.Context, id primitive.ObjectID) error {
	coll := m.db.Collection("images")
	meta, err := m.GetMetadata(ctx, id)
	if err != nil {
		return err
	}
	if meta.GridFSFileID != primitive.NilObjectID {
		if err := m.bucket.Delete(meta.GridFSFileID); err != nil {
			return err
		}
	}
	_, err = coll.DeleteOne(ctx, bson.M{"_id": id})
	return err
}
