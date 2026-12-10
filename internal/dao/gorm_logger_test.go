package dao

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"xiaotao-talk/internal/config"
	"xiaotao-talk/internal/model"
)

type noopConnPool struct{}

func (noopConnPool) PrepareContext(context.Context, string) (*sql.Stmt, error) {
	return nil, errors.New("noop")
}
func (noopConnPool) ExecContext(context.Context, string, ...interface{}) (sql.Result, error) {
	return nil, nil
}
func (noopConnPool) QueryContext(context.Context, string, ...interface{}) (*sql.Rows, error) {
	return nil, errors.New("noop")
}
func (noopConnPool) QueryRowContext(context.Context, string, ...interface{}) *sql.Row {
	return nil
}

func TestGormParameterizedLoggerHidesMessageContentOnErrorAndSlowSQL(t *testing.T) {
	var buf bytes.Buffer
	sqlLogger := NewGormLogger(log.New(&buf, "", 0), 10*time.Millisecond)

	dryDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      noopConnPool{},
		SkipInitializeWithVersion: true,
	}), &gorm.Config{
		DryRun: true,
		Logger: sqlLogger,
	})
	if err != nil {
		t.Fatalf("open dry-run GORM DB: %v", err)
	}

	const secretWriteFailBody = "SECRET_CHAT_BODY_ON_WRITE_FAILURE_8821"
	const secretSlowSQLBody = "SECRET_CHAT_BODY_ON_SLOW_QUERY_9943"

	stmtErr := dryDB.Create(&model.Message{
		Uuid:            "M_DRY_1",
		SessionId:       "S1",
		ConversationKey: "P:U1:U2",
		Seq:             1,
		SendId:          "U1",
		SendName:        "Alice",
		ReceiveId:       "U2",
		Content:         secretWriteFailBody,
		CreatedAt:       time.Now(),
	}).Statement

	stmtSlow := dryDB.Create(&model.Message{
		Uuid:            "M_DRY_2",
		SessionId:       "S1",
		ConversationKey: "P:U1:U2",
		Seq:             2,
		SendId:          "U1",
		SendName:        "Alice",
		ReceiveId:       "U2",
		Content:         secretSlowSQLBody,
		CreatedAt:       time.Now(),
	}).Statement

	type paramsFilter interface {
		ParamsFilter(ctx context.Context, sql string, params ...interface{}) (string, []interface{})
	}
	pf, ok := sqlLogger.(paramsFilter)
	if !ok {
		t.Fatal("expected NewGormLogger to implement gorm logger.ParamsFilter (ParameterizedQueries=true)")
	}
	filteredErrSQL, filteredErrVars := pf.ParamsFilter(context.Background(), stmtErr.SQL.String(), stmtErr.Vars...)
	if len(filteredErrVars) != 0 {
		t.Fatalf("expected ParamsFilter to strip all parameter values on error, got %v", filteredErrVars)
	}
	filteredSlowSQL, filteredSlowVars := pf.ParamsFilter(context.Background(), stmtSlow.SQL.String(), stmtSlow.Vars...)
	if len(filteredSlowVars) != 0 {
		t.Fatalf("expected ParamsFilter to strip all parameter values on slow SQL, got %v", filteredSlowVars)
	}

	buf.Reset()
	sqlLogger.Trace(context.Background(), time.Now(), func() (string, int64) {
		return dryDB.Dialector.Explain(filteredErrSQL, filteredErrVars...), 0
	}, errors.New("Error 1406 (22001): Data too long for column 'url'"))
	sqlLogger.Trace(context.Background(), time.Now().Add(-50*time.Millisecond), func() (string, int64) {
		return dryDB.Dialector.Explain(filteredSlowSQL, filteredSlowVars...), 1
	}, nil)

	logged := buf.String()
	if !strings.Contains(logged, "INSERT INTO `message`") || !strings.Contains(logged, "SLOW SQL") {
		t.Fatalf("expected parameterized SQL error & SLOW SQL entries in log output, got: %s", logged)
	}
	if strings.Contains(logged, secretWriteFailBody) {
		t.Fatalf("write-failure SQL log leaked chat message plaintext: %s", logged)
	}
	if strings.Contains(logged, secretSlowSQLBody) {
		t.Fatalf("slow-SQL log leaked chat message plaintext: %s", logged)
	}

	// When an isolated local *_auth_test MySQL database is active, also verify
	// real end-to-end GORM write failure and slow SQL against live MySQL.
	cfg := config.GetConfig()
	if GormDB != nil && cfg.MysqlConfig.Host == "127.0.0.1" && strings.HasSuffix(cfg.MysqlConfig.DatabaseName, "_auth_test") {
		buf.Reset()
		liveDB := GormDB.Session(&gorm.Session{
			Logger: NewGormLogger(log.New(&buf, "", 0), time.Nanosecond),
		})
		now := time.Now().UnixNano()
		uuid := "M_LOG_" + time.Now().Format("150405.000000")
		if len(uuid) > 20 {
			uuid = uuid[:20]
		}
		convKey := "P:U_LOG_1:U_LOG_2"
		t.Cleanup(func() {
			GormDB.Where("conversation_key = ?", convKey).Delete(&model.Message{})
		})

		if err := liveDB.Create(&model.Message{
			Uuid:            uuid,
			SessionId:       "S_LOG",
			ConversationKey: convKey,
			Seq:             now,
			SendId:          "U_LOG_1",
			SendName:        "LoggerTest",
			ReceiveId:       "U_LOG_2",
			Content:         secretSlowSQLBody,
			CreatedAt:       time.Now(),
		}).Error; err != nil {
			t.Fatalf("live slow-SQL insert failed unexpectedly: %v", err)
		}

		if err := liveDB.Create(&model.Message{
			Uuid:            uuid,
			SessionId:       "S_LOG",
			ConversationKey: convKey,
			Seq:             now + 1,
			SendId:          "U_LOG_1",
			SendName:        "LoggerTest",
			ReceiveId:       "U_LOG_2",
			Content:         secretWriteFailBody,
			CreatedAt:       time.Now(),
		}).Error; err == nil {
			t.Fatal("expected duplicate uuid insert to fail in live MySQL")
		}

		liveLogged := buf.String()
		if !strings.Contains(liveLogged, "SLOW SQL") || !strings.Contains(liveLogged, "Duplicate entry") {
			t.Fatalf("expected live SLOW SQL and Duplicate entry error in logs, got: %s", liveLogged)
		}
		if strings.Contains(liveLogged, secretSlowSQLBody) || strings.Contains(liveLogged, secretWriteFailBody) {
			t.Fatalf("live GORM SQL log leaked message plaintext: %s", liveLogged)
		}
	}
}
