package model

import "time"

type Session struct {
	Token  string    `gorm:"type:text;primaryKey"`
	Data   []byte    `gorm:"type:bytea;not null"`
	Expiry time.Time `gorm:"type:timestamptz;not null;index"`
}
