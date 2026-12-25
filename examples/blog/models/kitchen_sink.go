package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// KitchenSink is a record with one column per v1 form field, edited by the
// admin's kitchen-sink resource.
type KitchenSink struct {
	model.Model

	ID          int64                         `json:"id"`
	Name        string                        `json:"name"`
	Email       string                        `json:"email"`
	Website     string                        `json:"website"`
	Phone       string                        `json:"phone"`
	Passphrase  string                        `json:"passphrase"`
	Price       float64                       `json:"price"`
	Quantity    int64                         `json:"quantity"`
	Description string                        `json:"description"`
	Category    string                        `json:"category"`
	Country     string                        `json:"country"`
	City        string                        `json:"city"`
	Priority    string                        `json:"priority"`
	Newsletter  bool                          `json:"newsletter"`
	Active      bool                          `json:"active"`
	Features    db.JSON[[]string]             `json:"features"`
	Size        string                        `json:"size"`
	Channels    db.JSON[[]string]             `json:"channels"`
	StartsAt    *time.Time                    `json:"starts_at"`
	EndsAt      *time.Time                    `json:"ends_at"`
	LaunchDate  string                        `json:"launch_date"`
	OpeningTime string                        `json:"opening_time"`
	Tags        db.JSON[[]string]             `json:"tags"`
	Metadata    db.JSON[map[string]string]    `json:"metadata"`
	Color       string                        `json:"color"`
	Reference   string                        `json:"reference"`
	Variants    db.JSON[[]KitchenSinkVariant] `json:"variants"`
	Aliases     db.JSON[[]string]             `json:"aliases"`
	Rating      int64                         `json:"rating"`
	Notes       string                        `json:"notes"`
	Config      string                        `json:"config"`
	Content     db.JSON[[]KitchenSinkBlock]   `json:"content"`
	CreatedAt   time.Time                     `json:"created_at"`
	UpdatedAt   time.Time                     `json:"updated_at"`
}

// KitchenSinkBlock is one block of the kitchen sink's content builder: its
// kind and the values of the kind's fields.
type KitchenSinkBlock struct {
	Type string         `json:"type"`
	Data map[string]any `json:"data"`
}

// KitchenSinkVariant is one item of the kitchen sink's variants repeater.
type KitchenSinkVariant struct {
	SKU      string  `json:"sku"`
	Label    string  `json:"label"`
	Kind     string  `json:"kind"`
	Price    float64 `json:"price"`
	Discount float64 `json:"discount"`
}
