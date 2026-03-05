package data

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/go-redis/redis/v8"
)

var Client *mongo.Client

func ConnectDB() *mongo.Client {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Load .env file if it exists (local dev); in production env vars are set directly
	_ = godotenv.Load("../.env")

	mongoURI := os.Getenv("MONGODB_CONNECTION_URL")
	if mongoURI == "" {
		log.Fatal("MONGODB_CONNECTION_URL environment variable is required")
	}
	clientOptions := options.Client().ApplyURI(mongoURI)
	client, err := mongo.Connect(ctx, clientOptions)

	if err != nil {
		log.Fatal(err)
	}

	err = client.Ping(ctx, nil)

	if err != nil {
		log.Fatal(err)
	}

	log.Println("CONNECTED TO MONGODB")
	Client = client

	return client

}

var ctx = context.Background()

var Rdb *redis.Client

func InitRedis() {

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	redisPassword := os.Getenv("REDIS_PASSWORD")

	Rdb = redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       0,
	})

	// Only flush geonerd-namespaced keys, not the entire Redis instance.
	// This prevents destroying data from other applications sharing this Redis.
	var cursor uint64
	for {
		var keys []string
		var err error
		keys, cursor, err = Rdb.Scan(ctx, cursor, "geonerd:*", 100).Result()
		if err != nil {
			log.Printf("Warning: could not scan Redis keys: %v", err)
			break
		}
		if len(keys) > 0 {
			Rdb.Del(ctx, keys...)
		}
		if cursor == 0 {
			break
		}
	}

	pong, err := Rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Could not connect to Redis : %v", err)
	}

	fmt.Println("Connected to Redis (geonerd keys cleaned) : ", pong)

}
