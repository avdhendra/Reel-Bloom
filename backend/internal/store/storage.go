package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var (
	ErrNotFound          = errors.New("resource not found")
	ErrConflict          = errors.New("resource already exists")
	QueryTimeoutDuration = time.Second * 5
)

type Storage struct {
	
	Users interface {
		GetByID(context.Context, int64) (*User, error)
		GetByEmail(context.Context, string) (*User, error)
		Create(context.Context, *User) error
		
	}
	
	Reels interface {
		GetReel(context.Context, int64) (*Reel, error)
		GetFeed(context.Context, int64, int, *int64) ([]*Reel, error) 
		Create(context.Context, *Reel) error
		Delete(context.Context, int64, int64) error
		MarkSeen(context.Context, int64, int64) error                
		HasSeen(context.Context, int64, int64) (bool, error)   
		GetByUser(context.Context, int64, int, *int64) ([]*Reel, *int64, error)       
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
	
		Users:     &UserStore{db},
		
		Reels:     &ReelsStore{db},
	}
}


