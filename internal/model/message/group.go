package message

import (
	"chickchirick-messages/pkg/chirik_gorm_tweaks/time"
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GroupMessageRelation struct {
	gorm.Model `c_migrator:"enabled"`
	Id         int          `json:"id" gorm:"type:int;unique;primaryKey;autoIncrement"`
	MessageId  int          `json:"message_id" gorm:"type:int;not null;index"`
	Message    Message      `json:"message" gorm:"foreignKey:MessageId"`
	GroupId    uuid.UUID    `json:"group_id" gorm:"type:uuid;not null;index"`
	SenderId   int          `json:"sender_id" gorm:"type:int;not null;index;default:0"`
	Sender     UserRelation `json:"sender,omitempty" gorm:"foreignKey:SenderId;references:UserId"`
	CreatedAt  time.TimestampWithTimeZoneMicro
	UpdatedAt  time.TimestampWithTimeZoneMicro
	DeletedAt  gorm.DeletedAt `gorm:"index"`
}

// TableName stores the message-to-group relation separately from group metadata.
func (GroupMessageRelation) TableName() string { return "group_messages_relation" }

var GroupNotFoundErr = errors.New("group not found")

func CreateGroup(ctx context.Context, db *gorm.DB, g *GroupMessageRelation) error {
	return db.WithContext(ctx).Create(g).Error
}

func UpdateGroupById(ctx context.Context, db *gorm.DB, g *GroupMessageRelation, id int) error {
	var group GroupMessageRelation
	tx := db.WithContext(ctx)

	result := tx.First(&group, id)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return GroupNotFoundErr
	}

	return tx.Save(g).Error
}

func GetGroups(ctx context.Context, db *gorm.DB) ([]GroupMessageRelation, error) {
	var groups []GroupMessageRelation
	result := db.WithContext(ctx).Find(&groups)

	return groups, result.Error
}

func GetGroupById(ctx context.Context, db *gorm.DB, id int) (GroupMessageRelation, error) {
	var group GroupMessageRelation
	result := db.WithContext(ctx).First(&group, id)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return group, GroupNotFoundErr
	}

	return group, result.Error
}

func GetGroupByMessageId(ctx context.Context, db *gorm.DB, messageId int) (GroupMessageRelation, error) {
	var group GroupMessageRelation
	result := db.WithContext(ctx).Where("message_id = ?", messageId).First(&group)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return group, GroupNotFoundErr
	}
	return group, result.Error
}

func GetGroupsByGroupId(ctx context.Context, db *gorm.DB, groupId uuid.UUID) ([]GroupMessageRelation, error) {
	var groups []GroupMessageRelation
	result := db.WithContext(ctx).Where("group_id = ?", groupId).Find(&groups)
	return groups, result.Error
}

func DeleteGroupById(ctx context.Context, db *gorm.DB, id int) error {
	var group GroupMessageRelation
	tx := db.WithContext(ctx)

	result := tx.First(&group, id)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return GroupNotFoundErr
	}

	return tx.Delete(&GroupMessageRelation{}, id).Error
}
