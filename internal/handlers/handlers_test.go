package handlers

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Isc740/gym-image-server/internal/config"
	"github.com/Isc740/gym-image-server/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/zap"
)

type MockRepo struct {
	SaveFunc        func(ctx context.Context, meta *models.ImageMetadata, reader io.Reader) (*models.ImageMetadata, error)
	GetMetadataFunc func(ctx context.Context, id primitive.ObjectID) (*models.ImageMetadata, error)
	DownloadFunc    func(ctx context.Context, meta *models.ImageMetadata) (io.ReadCloser, error)
	DeleteFunc      func(ctx context.Context, id primitive.ObjectID) error
}

func (m *MockRepo) Save(ctx context.Context, meta *models.ImageMetadata, reader io.Reader) (*models.ImageMetadata, error) {
	return m.SaveFunc(ctx, meta, reader)
}

func (m *MockRepo) GetMetadata(ctx context.Context, id primitive.ObjectID) (*models.ImageMetadata, error) {
	return m.GetMetadataFunc(ctx, id)
}

func (m *MockRepo) Download(ctx context.Context, meta *models.ImageMetadata) (io.ReadCloser, error) {
	return m.DownloadFunc(ctx, meta)
}

func (m *MockRepo) Delete(ctx context.Context, id primitive.ObjectID) error {
	return m.DeleteFunc(ctx, id)
}

func (m *MockRepo) EnsureIndexes(ctx context.Context) error { return nil }

var cfg = &config.Config{ServerURL: "http://localhost"}

func TestUpload_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mock := &MockRepo{
		SaveFunc: func(ctx context.Context, meta *models.ImageMetadata, reader io.Reader) (*models.ImageMetadata, error) {
			buf := new(bytes.Buffer)
			io.Copy(buf, reader)
			meta.ID = primitive.NewObjectID()
			meta.Size = int64(buf.Len())
			now := time.Now()
			meta.CreatedAt = now
			meta.UpdatedAt = now
			return meta, nil
		},
	}
	logger := zap.NewNop().Sugar()
	handler := NewImageHandler(mock, logger, cfg)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("file", "../test-data/iuno.png")
	part.Write([]byte("file content"))
	writer.Close()

	req := httptest.NewRequest("POST", "/images/ejercicios", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{{Key: "category", Value: "ejercicios"}}

	handler.Upload(c)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestGetMetadata_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	expectedID := primitive.NewObjectID()
	mock := &MockRepo{
		GetMetadataFunc: func(ctx context.Context, id primitive.ObjectID) (*models.ImageMetadata, error) {
			assert.Equal(t, expectedID, id)
			return &models.ImageMetadata{
				ID:        id,
				Filename:  "test.png",
				ImageType: "ejercicios",
				Size:      123,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil
		},
	}
	logger := zap.NewNop().Sugar()
	handler := NewImageHandler(mock, logger, cfg)

	req := httptest.NewRequest("GET", "/images/ejercicios/"+expectedID.Hex(), nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{
		{Key: "id", Value: expectedID.Hex()},
		{Key: "category", Value: "ejercicios"},
	}

	handler.GetMetadata(c)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestDownload_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	expectedID := primitive.NewObjectID()
	content := []byte("filecontent")
	mock := &MockRepo{
		GetMetadataFunc: func(ctx context.Context, id primitive.ObjectID) (*models.ImageMetadata, error) {
			return &models.ImageMetadata{
				ID:          id,
				Filename:    "file.txt",
				ContentType: "text/plain",
				Size:        int64(len(content)),
				ImageType:   "misc",
			}, nil
		},
		DownloadFunc: func(ctx context.Context, meta *models.ImageMetadata) (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(content)), nil
		},
	}
	logger := zap.NewNop().Sugar()
	handler := NewImageHandler(mock, logger, cfg)

	req := httptest.NewRequest("GET", "/images/misc/"+expectedID.Hex()+"/download", nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{
		{Key: "id", Value: expectedID.Hex()},
		{Key: "category", Value: "misc"},
	}

	handler.Download(c)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestDelete_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testID := primitive.NewObjectID()
	var capturedID primitive.ObjectID

	mock := &MockRepo{
		DeleteFunc: func(ctx context.Context, id primitive.ObjectID) error {
			capturedID = id
			return nil
		},
	}

	logger := zap.NewNop().Sugar()
	handler := NewImageHandler(mock, logger, cfg)

	req := httptest.NewRequest("DELETE", "/images/ejercicios/"+testID.Hex(), nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{
		{Key: "id", Value: testID.Hex()},
		{Key: "category", Value: "ejercicios"},
	}

	handler.Delete(c)
	c.Writer.WriteHeaderNow()

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Equal(t, testID.Hex(), capturedID.Hex())
}

func TestUpload_InvalidCategory(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mock := &MockRepo{
		SaveFunc: func(ctx context.Context, meta *models.ImageMetadata, reader io.Reader) (*models.ImageMetadata, error) {
			return meta, nil
		},
	}
	logger := zap.NewNop().Sugar()
	handler := NewImageHandler(mock, logger, cfg)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("file", "../test-data/iuno.png")
	part.Write([]byte("file content"))
	writer.Close()

	req := httptest.NewRequest("POST", "/images/invalid-category", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{{Key: "category", Value: "invalid-category"}}

	handler.Upload(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
