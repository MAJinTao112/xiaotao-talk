package dao

import (
	"crypto/sha256"
	"database/sql"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"xiaotao-talk/internal/config"
	"xiaotao-talk/internal/model"
	"xiaotao-talk/pkg/enum/message/message_type_enum"
	"xiaotao-talk/pkg/zlog"
)

var GormDB *gorm.DB

// NewGormLogger builds a GORM SQL logger with ParameterizedQueries enabled so
// write errors and slow-SQL logs print '?' placeholders rather than sensitive
// parameter values such as chat message plaintext or credentials.
func NewGormLogger(writer logger.Writer, slowThreshold time.Duration) logger.Interface {
	if writer == nil {
		writer = log.New(os.Stdout, "\r\n", log.LstdFlags)
	}
	if slowThreshold <= 0 {
		slowThreshold = 200 * time.Millisecond
	}
	return logger.New(writer, logger.Config{
		SlowThreshold:             slowThreshold,
		LogLevel:                  logger.Warn,
		IgnoreRecordNotFoundError: true,
		ParameterizedQueries:      true,
		Colorful:                  false,
	})
}

func NewGormConfig() *gorm.Config {
	return &gorm.Config{
		Logger: NewGormLogger(nil, 200*time.Millisecond),
	}
}

func init() {
	conf := config.GetConfig()
	user := conf.MysqlConfig.User
	password := conf.MysqlConfig.Password
	host := conf.MysqlConfig.Host
	port := conf.MysqlConfig.Port
	databaseName := conf.MysqlConfig.DatabaseName
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, password, host, port, databaseName)
	var err error
	GormDB, err = gorm.Open(mysql.Open(dsn), NewGormConfig())
	if err != nil {
		if testing.Testing() {
			zlog.Warn("MySQL unavailable during unit tests: " + err.Error())
			return
		}
		zlog.Fatal(err.Error())
	}
	if err := migrate(GormDB, databaseName); err != nil {
		if testing.Testing() {
			zlog.Warn("MySQL migration failed during unit tests: " + err.Error())
			return
		}
		zlog.Fatal("MySQL migration failed: " + err.Error())
	}
}

func migrate(db *gorm.DB, databaseName string) error {
	// User, Chat and Moment can start together. MySQL advisory locks are
	// connection scoped: pin a connection so the lock covers DDL and backfill.
	sum := sha256.Sum256([]byte(databaseName))
	lockName := fmt.Sprintf("xiaotao-talk:migrate:%x", sum[:16])
	return db.Connection(func(conn *gorm.DB) (err error) {
		// Fresh statements retain the pinned SQL connection without reusing
		// the raw lock query's model or table name in the migrations.
		fresh := func() *gorm.DB { return conn.Session(&gorm.Session{NewDB: true}) }
		var locked sql.NullInt64
		if err := fresh().Raw("SELECT GET_LOCK(?, 30)", lockName).Scan(&locked).Error; err != nil {
			return err
		}
		if !locked.Valid || locked.Int64 != 1 {
			return fmt.Errorf("could not acquire schema migration lock")
		}
		defer func() {
			if unlockErr := fresh().Exec("DO RELEASE_LOCK(?)", lockName).Error; err == nil {
				err = unlockErr
			}
		}()
		return migrateSchema(fresh())
	})
}

func migrateSchema(db *gorm.DB) error {
	err := db.AutoMigrate(
		&model.UserInfo{},
		&model.GroupInfo{},
		&model.UserContact{},
		&model.Session{},
		&model.ContactApply{},
		&model.Message{},
		&model.ConversationSequence{},
		&model.RecallNotice{},
		&model.ConversationReadState{},
		&model.ChatImage{},
		&model.Moment{},
		&model.MomentMedia{},
		&model.MomentLike{},
		&model.MomentComment{},
		&model.MomentNotification{},
	)
	if err != nil {
		return err
	}
	return backfillMessageSequences(db)
}

// backfillMessageSequences assigns canonical conversation_key and monotonic seq
// to any pre-existing stored chat messages so incremental catch-up works on
// upgraded databases without losing older history.
func backfillMessageSequences(db *gorm.DB) error {
	storedTypes := []int8{
		message_type_enum.Text, message_type_enum.Voice, message_type_enum.File, message_type_enum.Image,
	}
	// Backfill updated_seq = seq for rows that already have seq assigned.
	if err := db.Model(&model.Message{}).
		Where("seq > 0 AND updated_seq = 0").
		UpdateColumn("updated_seq", gorm.Expr("seq")).Error; err != nil {
		return err
	}
	var legacyCount int64
	if err := db.Model(&model.Message{}).
		Where("type IN ? AND (conversation_key = '' OR seq = 0)", storedTypes).
		Count(&legacyCount).Error; err != nil {
		return err
	}
	if legacyCount == 0 {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		var legacy []model.Message
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("type IN ? AND (conversation_key = '' OR seq = 0)", storedTypes).
			Order("created_at ASC, id ASC").
			Find(&legacy).Error; err != nil {
			return err
		}
		if len(legacy) == 0 {
			return nil
		}
		counters := make(map[string]int64)
		for _, msg := range legacy {
			if msg.SendId == "" || msg.ReceiveId == "" {
				continue
			}
			key := model.ConversationKey(msg.SendId, msg.ReceiveId)
			lastSeq, loaded := counters[key]
			if !loaded {
				var seqRow model.ConversationSequence
				if err := tx.Clauses(clause.OnConflict{DoNothing: true}).
					Create(&model.ConversationSequence{ConversationKey: key, LastSeq: 0}).Error; err != nil {
					return err
				}
				if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
					Where("conversation_key = ?", key).First(&seqRow).Error; err != nil {
					return err
				}
				var maxSeq int64
				if err := tx.Model(&model.Message{}).
					Where("conversation_key = ?", key).
					Select("COALESCE(MAX(GREATEST(seq, updated_seq)), 0)").
					Scan(&maxSeq).Error; err != nil {
					return err
				}
				if maxSeq > seqRow.LastSeq {
					lastSeq = maxSeq
				} else {
					lastSeq = seqRow.LastSeq
				}
			}
			lastSeq++
			counters[key] = lastSeq
			if err := tx.Model(&model.Message{}).
				Where("id = ?", msg.Id).
				Updates(map[string]any{
					"conversation_key": key,
					"seq":              lastSeq,
					"updated_seq":      lastSeq,
				}).Error; err != nil {
				return err
			}
		}
		for key, lastSeq := range counters {
			if err := tx.Model(&model.ConversationSequence{}).
				Where("conversation_key = ?", key).
				Update("last_seq", lastSeq).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
