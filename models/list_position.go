package models

import (
	"github.com/Raaiyaann/project-management-app/models/types"
	"github.com/google/uuid"
)

type ListPosition struct {
	InternalID int64           `json:"internal_id" db:"internal_id" gorm:"primaryKey"`
	PublicID   uuid.UUID       `json:"public_id" db:"public_id" gorm:"public_id"`
	BoardID    int64           `json:"board_internal_id" db:"board_internal_id" gorm:"column:board_internal_id"`
	ListOrder  types.UUIDArray `json:"list_order"` // array dari uuid (nanti ini berasal dari custome tipe data sendiri)
}
