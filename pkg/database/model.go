package database

import "time"

type AuthRecord struct {
	ID        int64     `gorm:"primaryKey;autoIncrement:true"`
	RemoteIP  string    `gorm:"column:remote_ip;type:varchar(255)"`
	LocalPort int32     `gorm:"column:local_port;type:integer"`
	Protocol  string    `gorm:"column:protocol;type:varchar(255);index:protocol_index"`
	Username  string    `gorm:"column:username;type:varchar(255)"`
	Password  string    `gorm:"column:password;type:varchar(255)"`
	Status    int32     `gorm:"column:status;type:integer"` // 0: 认证成功, 1: 认证失败, 2: ban
	Log       string    `gorm:"column:log;type:text"`
	CreateAt  time.Time `gorm:"column:create_at;type:timestamp(6);default:CURRENT_TIMESTAMP"`
}

type BanIP struct {
	ID       int64     `gorm:"primaryKey;autoIncrement:true"`
	RemoteIP string    `gorm:"column:remote_ip;type:varchar(255)"`
	CreateAt time.Time `gorm:"column:create_at;type:timestamp(6);default:CURRENT_TIMESTAMP"`
}
