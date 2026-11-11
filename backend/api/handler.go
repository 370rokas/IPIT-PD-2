package api

import (
	"pd2/backend/data"
)

type Handler struct {
	db *data.DB
}

func New(db *data.DB) *Handler {
	return &Handler{db: db}
}
