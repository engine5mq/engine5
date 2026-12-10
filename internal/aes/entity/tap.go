package entity

import (
	"database/sql"
	"encoding/json"
	"engine5/internal/e5dbase"
	"time"
)

type AesEventTap struct {
	Id        string    `json:"id"`
	Time      time.Time `json:"time"`
	Level     string    `json:"level"`
	Kind      string    `json:"kind"`
	Instance  string    `json:"instance,omitempty"`
	Group     string    `json:"group,omitempty"`
	Subject   string    `json:"subject,omitempty"`
	MessageId string    `json:"messageId,omitempty"`
	Remote    string    `json:"remote,omitempty"`
	// Tap içeriği orijinal body'dir; konsol maskelemesinden bağımsızdır.
	Content string `json:"content,omitempty"`
	Err     string `json:"err,omitempty"`
	// Msg, olaya eşlik eden okunabilir kısa açıklamadır.
	Msg string `json:"msg,omitempty"`
	// IsError, RESPONSE olaylarında yanıtın hata olarak işaretlendiğini belirtir.
	IsError bool `json:"isError,omitempty"`
}

type AesDelivery struct {
	Id                string    `json:"id"`
	OriginalMessageId string    `json:"original_message_id"`
	Subject           string    `json:"subject"`
	Group             string    `json:"group"`
	Instance          string    `json:"instance"`
	Content           string    `json:"content"`
	State             string    `json:"state"`
	RetryCount        int64     `json:"retry_count"`
	AttemptMessageId  string    `json:"attempt_message_id"`
	NextActionAt      time.Time `json:"next_action_at"`
	LastError         string    `json:"last_error"`
	CompletedAt       time.Time `json:"completed_at"`
	// TargetInstance is the preferred retry consumer (target rules only).
	TargetInstance string `json:"target_instance,omitempty"`
	// RetryDeadline stops starting new retries after it (target rules' max_pending); zero is unlimited.
	RetryDeadline time.Time `json:"retry_deadline"`
	// Policy is snapshotted so restarting with different rules does not reset pending work.
	Policy json.RawMessage `json:"policy"`
}

func FromSqlRow(row *sql.Row) (interface{}, error) {
	var aet AesEventTap

	err := row.Scan(
		&aet.Id,
		&aet.Time,
		&aet.Level,
		&aet.Kind,
		&aet.Instance,
		&aet.Group,
		&aet.Subject,
		&aet.MessageId,
		&aet.Remote,
		&aet.Content,
		&aet.Err,
		&aet.Msg,
		&aet.IsError,
	)
	if err != nil {
		return nil, err
	}
	return aet, nil
}

func (AesEventTap) TableDefinition() e5dbase.TableDefinition {
	return AesEventTapTableDefinition()
}

func (aet AesEventTap) KeyValuePairs() []e5dbase.KeyValuePair {
	return []e5dbase.KeyValuePair{
		{
			Key:           "id",
			ValueSafeFunc: "DEFAULT_VALUE",
			Value:         aet.Id,
		},
		{Key: "time", Value: aet.Time},
		{Key: "level", Value: aet.Level},
		{Key: "kind", Value: aet.Kind},
		{Key: "instance", Value: aet.Instance},
		{Key: "instance_group", Value: aet.Group},
		{Key: "subject", Value: aet.Subject},
		{Key: "message_id", Value: aet.MessageId},
		{Key: "remote", Value: aet.Remote},
		{Key: "content", Value: aet.Content},
		{Key: "err", Value: aet.Err},
		{Key: "msg", Value: aet.Msg},
		{Key: "is_error", Value: aet.IsError},
	}
}

func AesEventTapTableName() string {
	return "aes_event_tap"
}

func AesEventTapTableDefinition() e5dbase.TableDefinition {
	return e5dbase.TableDefinition{
		Name: AesEventTapTableName(),
		Columns: []e5dbase.ColumnDefinition{
			{
				Name:         "id",
				Type:         "varchar",
				IsPrimaryKey: true,
				Length:       36,
				SafeFunc:     "UUID",
			},
			{
				Name:      "time",
				Type:      "timestamp",
				IsNotNull: true,
				SafeFunc:  "CURRENT_TIMESTAMP",
			},
			{
				Name:      "level",
				Type:      "varchar",
				Length:    32,
				IsNotNull: true,
			},
			{
				Name:      "kind",
				Type:      "varchar",
				IsNotNull: true,
				Length:    64,
			},
			{
				Name:   "instance",
				Type:   "varchar",
				Length: 128,
			},
			{
				Name:   "instance_group",
				Type:   "varchar",
				Length: 128,
			},
			{
				Name:   "subject",
				Type:   "varchar",
				Length: 255,
			},
			{
				Name:   "message_id",
				Type:   "varchar",
				Length: 128,
			},
			{
				Name:   "remote",
				Type:   "varchar",
				Length: 255,
			},
			{
				Name: "content",
				Type: "longtext",
			},
			{
				Name: "err",
				Type: "mediumtext",
			},
			{
				Name: "msg",
				Type: "mediumtext",
			},
			{
				Name:         "is_error",
				Type:         "boolean",
				IsNotNull:    true,
				DefaultValue: 0,
			},
		},
	}
}
