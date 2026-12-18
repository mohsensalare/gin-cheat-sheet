package main

import "time"

// Author is models.Model: one struct = one table ("authors"), one field = one column.
type Author struct {
	ID        uint      `gorm:"primaryKey"`
	Name      string    `gorm:"size:100;not null"`
	Birthdate time.Time `gorm:"type:date;not null"`
}

type Publisher struct {
	ID       uint   `gorm:"primaryKey"`
	Name     string `gorm:"size:100;not null"`
	Location string `gorm:"size:100;not null"`
}

// Book has two foreign keys. Each one is two fields:
// AuthorID is the column (book.author_id), Author is the related object (book.author).
type Book struct {
	ID              uint      `gorm:"primaryKey"`
	Title           string    `gorm:"size:200;not null"`
	PublicationDate time.Time `gorm:"type:date;not null"`
	AuthorID        uint      `gorm:"not null;index"`
	Author          Author    `gorm:"constraint:OnDelete:CASCADE"`
	PublisherID     uint      `gorm:"not null;index"`
	Publisher       Publisher `gorm:"constraint:OnDelete:CASCADE"`
}

// String is __str__.
func (b Book) String() string { return b.Title }

// User is a minimal django.contrib.auth User.
type User struct {
	ID           uint   `gorm:"primaryKey"`
	Username     string `gorm:"size:150;uniqueIndex;not null"`
	PasswordHash string `gorm:"not null"`
}

// Token is rest_framework.authtoken's Token.
type Token struct {
	Key    string `gorm:"primaryKey;size:40"`
	UserID uint   `gorm:"uniqueIndex;not null"`
	User   User   `gorm:"constraint:OnDelete:CASCADE"`
}
