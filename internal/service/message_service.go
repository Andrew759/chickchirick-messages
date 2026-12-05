package service

import (
	"context"
	"fmt"
	"log/slog"

	"chickchirick-messages/internal/gen/messenger"
	"chickchirick-messages/internal/model/message"

	"gorm.io/gorm"
)

// CreateMessage persists a personal (1-to-1) message together with its status,
// meta and personal mapping inside a single transaction.
func CreateMessage(
	ctx context.Context,
	db *gorm.DB,
	req *messenger.SendMessageRequest,
	userRelation message.UserRelation,
) (message.Message, error) {
	var msg message.Message

	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		msg = message.Message{Text: req.Text}
		if err := tx.Create(&msg).Error; err != nil {
			return fmt.Errorf("create message: %w", err)
		}

		// Status is created with defaults; read-tracking is left for a later iteration.
		msgStatus := message.Status{MessageId: msg.Id}
		if err := tx.Create(&msgStatus).Error; err != nil {
			return fmt.Errorf("create status: %w", err)
		}

		var respondMessageID *int
		if req.RespondMessageId != nil {
			val := int(*req.RespondMessageId)
			respondMessageID = &val
		}

		msgMeta := message.Meta{
			MessageId:        msg.Id,
			MessageStatusId:  msgStatus.Id,
			RespondMessageId: respondMessageID,
		}
		if err := tx.Create(&msgMeta).Error; err != nil {
			return fmt.Errorf("create meta: %w", err)
		}

		msgPersonal := message.Personal{
			MessageId:   msg.Id,
			SenderId:    userRelation.UserId,
			RecipientId: int(req.RecipientId),
		}
		if err := tx.Create(&msgPersonal).Error; err != nil {
			return fmt.Errorf("create personal: %w", err)
		}
		return nil
	})
	if err != nil {
		return message.Message{}, err
	}
	return msg, nil
}

// DeleteMessageForUser soft-deletes a personal message. Only the original sender
// is allowed to delete. An audit record is written; failure of the audit write
// is logged but does not roll back the delete.
func DeleteMessageForUser(
	ctx context.Context,
	db *gorm.DB,
	messageID int,
	userID int,
) (message.Personal, error) {
	var personal message.Personal

	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, err := message.GetPersonalByMessageId(ctx, tx, messageID)
		if err != nil {
			return err
		}
		if p.SenderId != userID {
			return fmt.Errorf("forbidden: only sender can delete the message")
		}

		if err := message.DeleteMessageById(ctx, tx, messageID); err != nil {
			return err
		}

		d := message.Deleted{
			MessageId: messageID,
			UserId:    userID,
		}
		if auditErr := message.CreateDeleted(ctx, tx, &d); auditErr != nil {
			slog.Warn("failed to write deleted-message audit",
				"message_id", messageID,
				"user_id", userID,
				"err", auditErr,
			)
		}

		personal = p
		return nil
	})

	return personal, err
}
