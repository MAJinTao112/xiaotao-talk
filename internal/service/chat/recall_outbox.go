package chat

import (
	"context"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/model"
	"xiaotao-talk/pkg/zlog"
)

const (
	recallPollInterval = 500 * time.Millisecond
	recallPublishLimit = 5 * time.Second
	recallLease        = 15 * time.Second
)

type recallPublisher func(context.Context, model.RecallNotice) error

func RunRecallOutbox(ctx context.Context) {
	ticker := time.NewTicker(recallPollInterval)
	defer ticker.Stop()
	for ctx.Err() == nil {
		if err := publishDueRecallNotices(ctx, dao.GormDB, publishRecallNotice); err != nil && ctx.Err() == nil {
			zlog.Error("process recall outbox failed", zap.Error(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func publishDueRecallNotices(ctx context.Context, db *gorm.DB, publish recallPublisher) error {
	db = db.WithContext(ctx)
	var notices []model.RecallNotice
	if err := db.Where("next_attempt_at <= ?", time.Now()).Order("next_attempt_at").Limit(32).Find(&notices).Error; err != nil {
		return err
	}
	for _, notice := range notices {
		now := time.Now()
		attempt := notice.Attempts + 1
		// Lease the row without holding a database lock while publishing. After a
		// crash it becomes eligible again. The attempt number fences stale workers.
		claim := db.Model(&model.RecallNotice{}).
			Where("message_uuid = ? AND updated_seq = ? AND attempts = ? AND next_attempt_at <= ?",
				notice.MessageUUID, notice.UpdatedSeq, notice.Attempts, now).
			Updates(map[string]any{"attempts": attempt, "next_attempt_at": now.Add(recallLease)})
		if claim.Error != nil {
			return claim.Error
		}
		if claim.RowsAffected == 0 {
			continue
		}
		publishCtx, cancel := context.WithTimeout(ctx, recallPublishLimit)
		err := publish(publishCtx, notice)
		cancel()
		owned := db.Where("message_uuid = ? AND updated_seq = ? AND attempts = ?",
			notice.MessageUUID, notice.UpdatedSeq, attempt)
		if err == nil {
			if err := owned.Delete(&model.RecallNotice{}).Error; err != nil {
				return err
			}
			continue
		}
		zlog.Warn("recall notification will be retried",
			zap.String("message_id", notice.MessageUUID), zap.Int64("updated_seq", notice.UpdatedSeq),
			zap.Uint("attempt", attempt), zap.Error(err))
		if err := owned.Model(&model.RecallNotice{}).
			Update("next_attempt_at", time.Now().Add(recallRetryDelay(attempt))).Error; err != nil {
			return err
		}
	}
	return nil
}

func recallRetryDelay(attempt uint) time.Duration {
	// First retry is prompt; repeated outages back off to a 30-second ceiling.
	return min(time.Second<<min(attempt-1, 5), 30*time.Second)
}
