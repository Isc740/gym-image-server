package config

import (
	"fmt"
	"os"
)

type Config struct {
	MongoURI   string
	MongoDB    string
	ServerAddr string
	ServerURL  string
}

func New() *Config {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017"
	}
	db := os.Getenv("MONGO_DB")
	if db == "" {
		db = "image_server"
	}
	addr := os.Getenv("SERVER_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	serverUrl := os.Getenv("SERVER_URL")
	if serverUrl == "" {
		serverUrl = fmt.Sprintf("http://localhost:%s", addr)
	}
	return &Config{
		MongoURI:   uri,
		MongoDB:    db,
		ServerAddr: addr,
		ServerURL:  serverUrl,
	}
}

func (c *Config) String() string {
	return fmt.Sprintf("mongo=%s db=%s addr=%s", c.MongoURI, c.MongoDB, c.ServerAddr)
}
