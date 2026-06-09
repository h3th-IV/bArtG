package repositories

import (
	"context"
	"time"

	"github.com/bArtG/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type TaskRepository struct {
	col *mongo.Collection
}

func NewTaskRepository(db *Database) *TaskRepository {
	return &TaskRepository{col: db.Collection(ColTasks)}
}

func (r *TaskRepository) Create(ctx context.Context, task *models.Task) error {
	now := time.Now()
	task.CreatedAt = now
	task.UpdatedAt = now
	task.Status = models.TaskStatusPending
	task.Version = 1

	res, err := r.col.InsertOne(ctx, task)
	if err != nil {
		return err
	}
	task.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *TaskRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*models.Task, error) {
	var task models.Task
	err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&task)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *TaskRepository) ListByAssignee(ctx context.Context, assigneeID, facilityID primitive.ObjectID) ([]models.Task, error) {
	opts := options.Find().SetSort(bson.D{{Key: "dueAt", Value: 1}})
	cursor, err := r.col.Find(ctx, bson.M{
		"assignedTo": assigneeID,
		"facilityId": facilityID,
		"status":     bson.M{"$ne": models.TaskStatusCancelled},
	}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var tasks []models.Task
	if err := cursor.All(ctx, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *TaskRepository) ListByResident(ctx context.Context, residentID primitive.ObjectID) ([]models.Task, error) {
	opts := options.Find().SetSort(bson.D{{Key: "dueAt", Value: -1}})
	cursor, err := r.col.Find(ctx, bson.M{"residentId": residentID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var tasks []models.Task
	if err := cursor.All(ctx, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *TaskRepository) ListByFacility(ctx context.Context, facilityID primitive.ObjectID) ([]models.Task, error) {
	opts := options.Find().SetSort(bson.D{{Key: "dueAt", Value: 1}})
	cursor, err := r.col.Find(ctx, bson.M{
		"facilityId": facilityID,
		"status":     bson.M{"$ne": models.TaskStatusCancelled},
	}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var tasks []models.Task
	if err := cursor.All(ctx, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *TaskRepository) Update(ctx context.Context, task *models.Task) error {
	task.UpdatedAt = time.Now()
	task.Version++
	_, err := r.col.ReplaceOne(ctx, bson.M{"_id": task.ID}, task)
	return err
}

func (r *TaskRepository) ListUpdatedSince(ctx context.Context, facilityID primitive.ObjectID, since time.Time) ([]models.Task, error) {
	cursor, err := r.col.Find(ctx, bson.M{
		"facilityId": facilityID,
		"updatedAt":  bson.M{"$gt": since},
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var tasks []models.Task
	if err := cursor.All(ctx, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}
