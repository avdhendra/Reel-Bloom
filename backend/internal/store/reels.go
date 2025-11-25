package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type Reel struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"userId"`
	Username  string    `json:"username"`
	Title     string    `json:"title"`
	S3Key     string    `json:"s3_key"`
	URL       string    `json:"url,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type ReelsStore struct{ db *sql.DB }

func (s *ReelsStore) GetReel(ctx context.Context, id int64) (*Reel, error) {
	const q = `
		SELECT r.id, r.user_id, u.username, r.title, r.s3_key, r.url, r.created_at
		FROM reels r
		JOIN users u ON u.id = r.user_id
		WHERE r.id = $1
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	var r Reel
	err := s.db.QueryRowContext(ctx, q, id).Scan(
		&r.ID, &r.UserID, &r.Username, &r.Title, &r.S3Key, &r.URL, &r.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &r, nil
}

func (s *ReelsStore) GetFeed(ctx context.Context, userID int64, limit int, cursorID *int64) ([]*Reel, error) {
	// Desc by id for stable cursor pagination
	var rows *sql.Rows
	var err error

	if cursorID != nil {
		rows, err = s.db.QueryContext(ctx, `
			SELECT r.id, r.user_id, u.username, r.title, r.s3_key, r.url, r.created_at
			FROM reels r
			JOIN users u ON u.id = r.user_id
			WHERE r.id < $2
			  AND NOT EXISTS (
			    SELECT 1 FROM reel_seen rs
			    WHERE rs.user_id = $1 AND rs.reel_id = r.id
			  )
			ORDER BY r.id DESC
			LIMIT $3
		`, userID, *cursorID, limit)
	} else {
		rows, err = s.db.QueryContext(ctx, `
			SELECT r.id, r.user_id, u.username, r.title, r.s3_key, r.url, r.created_at
			FROM reels r
			JOIN users u ON u.id = r.user_id
			WHERE NOT EXISTS (
			    SELECT 1 FROM reel_seen rs
			    WHERE rs.user_id = $1 AND rs.reel_id = r.id
			)
			ORDER BY r.id DESC
			LIMIT $2
		`, userID, limit)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*Reel
	for rows.Next() {
		var r Reel
		if err := rows.Scan(
			&r.ID, &r.UserID, &r.Username,
			&r.Title, &r.S3Key, &r.URL, &r.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, &r)
	}
	return out, rows.Err()
}

func (s *ReelsStore) Create(ctx context.Context, r *Reel) error {
	const q = `
	  INSERT INTO reels (user_id, title, s3_key, url)
	  VALUES ($1, $2, $3, $4)
	  RETURNING id, created_at
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	return s.db.QueryRowContext(ctx, q, r.UserID, r.Title, r.S3Key, r.URL).
		Scan(&r.ID, &r.CreatedAt)
}

func (s *ReelsStore) Delete(ctx context.Context, id int64, owner int64) error {
	const q = `DELETE FROM reels WHERE id = $1 AND user_id = $2`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	res, err := s.db.ExecContext(ctx, q, id, owner)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}


func (s *ReelsStore) MarkSeen(ctx context.Context, userID, reelID int64) error {
	const q = `
		INSERT INTO reel_seen (user_id, reel_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, reel_id) DO UPDATE
		SET seen_at = NOW()
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	_, err := s.db.ExecContext(ctx, q, userID, reelID)
	return err
}

func (s *ReelsStore) HasSeen(ctx context.Context, userID, reelID int64) (bool, error) {
	const q = `SELECT 1 FROM reel_seen WHERE user_id = $1 AND reel_id = $2`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	var tmp int
	if err := s.db.QueryRowContext(ctx, q, userID, reelID).Scan(&tmp); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}


func (s *ReelsStore) GetByUser(ctx context.Context, userID int64, limit int, cursorID *int64) ([]*Reel, *int64, error) {
	   var (
        rows *sql.Rows
        err  error
    )

    if cursorID != nil {
        // page *older* reels from this user only
        rows, err = s.db.QueryContext(ctx, `
            SELECT id, user_id, title, s3_key, url, created_at
            FROM reels
            WHERE user_id = $1
              AND id < $2
            ORDER BY id DESC
            LIMIT $3
        `, userID, *cursorID, limit)
    } else {
        rows, err = s.db.QueryContext(ctx, `
            SELECT id, user_id, title, s3_key, url, created_at
            FROM reels
            WHERE user_id = $1
            ORDER BY id DESC
            LIMIT $2
        `, userID, limit)
    }
    if err != nil {
        return nil, nil, err
    }
    defer rows.Close()

    var res []*Reel
    var lastID *int64

    for rows.Next() {
        var r Reel
        if err := rows.Scan(&r.ID, &r.UserID, &r.Title, &r.S3Key, &r.URL, &r.CreatedAt); err != nil {
            return nil, nil, err
        }
        res = append(res, &r)
        lastID = &r.ID
    }

    return res, lastID, rows.Err()
}
