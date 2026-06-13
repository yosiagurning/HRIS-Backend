// pkg/migration/migrations/015_create_break_time.go
package migrations

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func CreateBreakTime() (int, string, string, func(*mongo.Database) error, func(*mongo.Database) error) {
	version := 11 // ✅ sesuaikan urutan migration Anda
	name := "create_break_time"
	description := "Create break_time collection and indexes"

	up := func(db *mongo.Database) error {
		ctx := context.Background()
		collection := db.Collection("break_time")

		indexModels := []mongo.IndexModel{
			{
				Keys:    bson.D{{Key: "user_id", Value: 1}},
				Options: options.Index().SetName("idx_user_id"),
			},
			{
				Keys:    bson.D{{Key: "date", Value: 1}},
				Options: options.Index().SetName("idx_date"),
			},
			{
				Keys:    bson.D{{Key: "start_time", Value: 1}},
				Options: options.Index().SetName("idx_start_time"),
			},
			{
				Keys:    bson.D{{Key: "end_time", Value: 1}},
				Options: options.Index().SetName("idx_end_time"),
			},
			{
				Keys:    bson.D{{Key: "status", Value: 1}},
				Options: options.Index().SetName("idx_status"),
			},
			{
				Keys:    bson.D{{Key: "created_at", Value: -1}},
				Options: options.Index().SetName("idx_created_at"),
			},

			// Optional unique guard: 1 break record per user per date+time range
			{
				Keys: bson.D{
					{Key: "user_id", Value: 1},
					{Key: "date", Value: 1},
					{Key: "start_time", Value: 1},
					{Key: "end_time", Value: 1},
				},
				Options: options.Index().
					SetUnique(true).
					SetName("uniq_user_date_start_end"),
			},
		}

		_, err := collection.Indexes().CreateMany(ctx, indexModels)
		if err != nil {
			return fmt.Errorf("failed to create indexes: %w", err)
		}

		return nil
	}

	down := func(db *mongo.Database) error {
		ctx := context.Background()
		return db.Collection("break_time").Drop(ctx)
	}

	return version, name, description, up, down
}