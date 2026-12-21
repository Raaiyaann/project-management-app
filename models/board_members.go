package models

import "time"
// dibawah ini menggunakan model dengan composite primary key
// alasannya ini model sebagai penghubung user dan board, dimana model ini sebagai model many-to-many
// ingat pada ERD jika ada model yang memungkinkan many-to-many maka itu dibuatkan model terpisah sebagai penghubung

type BoardMembers struct {
	BoardInternalID int64     `json:"board_internal_id" db:"board_internal_id" gorm:"board_internal_id;primaryKey"`
	UserInternalID int64     `json:"user_internal_id" db:"user_internal_id" gorm:"user_internal_id;primaryKey"`
	JoinedAt       time.Time `json:"joined_at"`
}
