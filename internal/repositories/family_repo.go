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

type FamilyRepository struct {
	msgCol    *mongo.Collection
	inviteCol *mongo.Collection
	mediaCol  *mongo.Collection
}

func NewFamilyRepository(db *Database) *FamilyRepository {
	return &FamilyRepository{
		msgCol:    db.Collection(ColFamilyMessages),
		inviteCol: db.Collection(ColFamilyInvites),
		mediaCol:  db.Collection(ColMediaFeed),
	}
}

func (r *FamilyRepository) CreateMessage(ctx context.Context, msg *models.FamilyMessage) error {
	msg.CreatedAt = time.Now()
	res, err := r.msgCol.InsertOne(ctx, msg)
	if err != nil {
		return err
	}
	msg.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *FamilyRepository) ListMessages(ctx context.Context, residentID primitive.ObjectID) ([]models.FamilyMessage, error) {
	opts := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}})
	cursor, err := r.msgCol.Find(ctx, bson.M{"residentId": residentID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var messages []models.FamilyMessage
	if err := cursor.All(ctx, &messages); err != nil {
		return nil, err
	}
	return messages, nil
}

func (r *FamilyRepository) MarkMessageRead(ctx context.Context, id primitive.ObjectID) error {
	now := time.Now()
	_, err := r.msgCol.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{"readAt": now}})
	return err
}

func (r *FamilyRepository) CreateInvite(ctx context.Context, invite *models.FamilyInvite) error {
	invite.CreatedAt = time.Now()
	res, err := r.inviteCol.InsertOne(ctx, invite)
	if err != nil {
		return err
	}
	invite.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *FamilyRepository) FindInviteByToken(ctx context.Context, token string) (*models.FamilyInvite, error) {
	var invite models.FamilyInvite
	err := r.inviteCol.FindOne(ctx, bson.M{
		"token":     token,
		"used":      false,
		"expiresAt": bson.M{"$gt": time.Now()},
	}).Decode(&invite)
	if err != nil {
		return nil, err
	}
	return &invite, nil
}

func (r *FamilyRepository) MarkInviteUsed(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.inviteCol.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{"used": true}})
	return err
}

func (r *FamilyRepository) CreateMediaItem(ctx context.Context, item *models.MediaFeedItem) error {
	item.CreatedAt = time.Now()
	res, err := r.mediaCol.InsertOne(ctx, item)
	if err != nil {
		return err
	}
	item.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *FamilyRepository) ListMediaByResident(ctx context.Context, residentID primitive.ObjectID) ([]models.MediaFeedItem, error) {
	opts := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}})
	cursor, err := r.mediaCol.Find(ctx, bson.M{"residentId": residentID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var items []models.MediaFeedItem
	if err := cursor.All(ctx, &items); err != nil {
		return nil, err
	}
	return items, nil
}
