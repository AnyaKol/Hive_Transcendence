// Package matches the folder
package models

import "time"

// User is one account. GORM stores it in the "users" table.
type User struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	EmailHash      string    `json:"-" gorm:"uniqueIndex;not null"`
	EmailEncrypted []byte    `json:"-" gorm:"not null"`
	PasswordHash   string    `json:"-" gorm:"not null"`
	DisplayName    string    `json:"displayName" gorm:"not null"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}
