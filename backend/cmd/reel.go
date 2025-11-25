package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path"
	"reel-bloom/internal/store"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/go-chi/chi/v5"
)

// ---------- S3 presigned upload ----------

type presignUploadRequest struct {
	Ext   string `json:"ext"`   // ".mp4", ".mov"
	Title string `json:"title"` 
}

type presignUploadResponse struct {
	Key      string `json:"key"`
	PutURL   string `json:"put_url"`
	Mime     string `json:"mime"`
	ExpireIn int64  `json:"expire_in_seconds"`
}

type createReelRequest struct {
	Title string `json:"title" validate:"required,max=255"`
	Key   string `json:"key" validate:"required"` 
}

type reelResponse struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"userId"`
	Username    string    `json:"username"`
	Title       string    `json:"title"`
	PlaybackURL string    `json:"playback_url"`
	CreatedAt   time.Time `json:"created_at"`
	AlreadySeen bool      `json:"already_seen"`
}

type feedItem struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"userId"`
	Username    string    `json:"username"` 
	Title       string    `json:"title"`
	PlaybackURL string    `json:"playback_url"`
	CreatedAt   time.Time `json:"created_at"`
	AlreadySeen bool      `json:"already_seen"`
}

type feedResponse struct {
	Items  []feedItem `json:"items"`
	Cursor *int64     `json:"cursor,omitempty"` 
}

func (app *application) getPresignedUploadURL(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(userCtx).(*store.User)

	var req presignUploadRequest
	if err := readJSON(w, r, &req); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	ext := strings.ToLower(strings.TrimSpace(req.Ext))
	if ext == "" || (ext != ".mp4" && ext != ".mov" && ext != ".webm") {
		app.badRequestResponse(w, r, errors.New("unsupported extension"))
		return
	}

	key := path.Join(app.config.s3.basePath, fmt.Sprintf("%d", user.ID), randomID()+ext)
	mime := mimeFromExt(ext)

	putReq := &s3.PutObjectInput{
		Bucket:      aws.String(app.config.s3.bucket),
		Key:         aws.String(key),
		ACL:         s3types.ObjectCannedACLPrivate,
		ContentType: aws.String(mime),
	}
	ps, err := app.s3Presign.PresignPutObject(r.Context(), putReq, func(po *s3.PresignOptions) {
		po.Expires = app.config.s3.presignPUTTTL
	})
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	_ = app.jsonResponse(w, http.StatusOK, "", presignUploadResponse{
		Key: key, PutURL: ps.URL, Mime: mime, ExpireIn: int64(app.config.s3.presignPUTTTL.Seconds()),
	})
}

func mimeFromExt(ext string) string {
	switch ext {
	case ".mp4":
		return "video/mp4"
	case ".mov":
		return "video/quicktime"
	case ".webm":
		return "video/webm"
	default:
		return "application/octet-stream"
	}
}

// ---------- Create reel row after upload ----------



func (app *application) createReelHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(userCtx).(*store.User)

	var req createReelRequest
	if err := readJSON(w, r, &req); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	if req.Key == "" || req.Title == "" {
		app.badRequestResponse(w, r, errors.New("title and key required"))
		return
	}
	// sanity: user path prefix matches
	if !strings.HasPrefix(req.Key, path.Join(app.config.s3.basePath, fmt.Sprintf("%d", user.ID))) {
		app.badRequestResponse(w, r, errors.New("key not owned by user"))
		return
	}

	rec := &store.Reel{
		UserID: user.ID,
		Title:  req.Title,
		S3Key:  req.Key,
	}
	if err := app.store.Reels.Create(r.Context(), rec); err != nil {
		app.internalServerError(w, r, err)
		return
	}
	_ = app.jsonResponse(w, http.StatusCreated, "", rec)
}

// ---------- Get reel (returns signed GET url) ----------



func (app *application) getReelHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(userCtx).(*store.User)
	reelID, _ := strconv.ParseInt(chi.URLParam(r, "reelID"), 10, 64)

	rec, err := app.store.Reels.GetReel(r.Context(), reelID)
	if err != nil {
		app.notFoundResponse(w, r, err)
		return
	}

	getURL, err := app.presignGet(r.Context(), rec.S3Key)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	// check Redis bloom first
	seen := false
	if app.cacheStorage.Seen != nil {
		seen, _ = app.cacheStorage.Seen.Exists(r.Context(), user.ID, rec.ID)
	}
	// DB is source of truth if Redis says "not seen"
	if !seen {
		seen, _ = app.store.Reels.HasSeen(r.Context(), user.ID, rec.ID)
	}

	resp := reelResponse{
		ID:          rec.ID,
		UserID:      rec.UserID,
		Username:    rec.Username,
		Title:       rec.Title,
		PlaybackURL: getURL,
		CreatedAt:   rec.CreatedAt,
		AlreadySeen: seen,
	}
	_ = app.jsonResponse(w, http.StatusOK, "", resp)
}

func (app *application) presignGet(ctx context.Context, key string) (string, error) {
	ps, err := app.s3Presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(app.config.s3.bucket),
		Key:    aws.String(key),
	}, func(po *s3.PresignOptions) {
		po.Expires = app.config.s3.presignGETTTL
	})
	if err != nil {
		return "", err
	}
	return ps.URL, nil
}



func (app *application) getMyReelsHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(userCtx).(*store.User)

    limit := 21
    if q := r.URL.Query().Get("limit"); q != "" {
        if n, err := strconv.Atoi(q); err == nil && n > 0 && n <= 50 {
            limit = n
        }
    }

    var cursor *int64
    if c := r.URL.Query().Get("cursor"); c != "" {
        if id, err := strconv.ParseInt(c, 10, 64); err == nil && id > 0 {
            cursor = &id
        }
    }

    rows, nextCursor, err := app.store.Reels.GetByUser(r.Context(), user.ID, limit, cursor)
    if err != nil {
        app.internalServerError(w, r, err)
        return
    }

    // reuse your feedItem / feedResponse types
    items := make([]feedItem, 0, len(rows))
    for _, rec := range rows {
        url, err := app.presignGet(r.Context(), rec.S3Key)
        if err != nil {
            continue
        }
        items = append(items, feedItem{
            ID:          rec.ID,
            UserID:      rec.UserID,
            Title:       rec.Title,
            PlaybackURL: url,
            CreatedAt:   rec.CreatedAt,
            AlreadySeen: false, // irrelevant for own uploads
        })
    }

    _ = app.jsonResponse(w, http.StatusOK, "", feedResponse{
        Items:  items,
        Cursor: nextCursor,
    })
}




// ---------- Feed with infinite scroll + seen flag ----------




func (app *application) getFeedHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(userCtx).(*store.User)

	limit := 10
	if q := r.URL.Query().Get("limit"); q != "" {
		if n, err := strconv.Atoi(q); err == nil && n > 0 && n <= 50 {
			limit = n
		}
	}
	var cursor *int64
	if c := r.URL.Query().Get("cursor"); c != "" {
		if id, err := strconv.ParseInt(c, 10, 64); err == nil && id > 0 {
			cursor = &id
		}
	}

	rows, err := app.store.Reels.GetFeed(r.Context(), user.ID, limit, cursor)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	items := make([]feedItem, 0, len(rows))
	var nextCursor *int64

	for i, rec := range rows {
		url, err := app.presignGet(r.Context(), rec.S3Key)
		if err != nil {
			continue
		}

		// feed only returns unseen reels, so AlreadySeen is always false
		items = append(items, feedItem{
			ID:          rec.ID,
			UserID:      rec.UserID,
			Username:    rec.Username,
			Title:       rec.Title,
			PlaybackURL: url,
			CreatedAt:   rec.CreatedAt,
			AlreadySeen: false,
		})
		if i == len(rows)-1 {
			nextCursor = &rec.ID
		}
	}

	_ = app.jsonResponse(w, http.StatusOK, "", feedResponse{
		Items: items, Cursor: nextCursor,
	})
}

// ---------- Mark seen ----------

func (app *application) markSeenHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(userCtx).(*store.User)
	reelID, _ := strconv.ParseInt(chi.URLParam(r, "reelID"), 10, 64)
	if reelID <= 0 {
		app.badRequestResponse(w, r, errors.New("invalid reel id"))
		return
	}

	// DB is source of truth
	if err := app.store.Reels.MarkSeen(r.Context(), user.ID, reelID); err != nil {
		app.internalServerError(w, r, err)
		return
	}

	// Redis bloom is fast cache
	if app.cacheStorage.Seen != nil {
		_ = app.cacheStorage.Seen.Add(r.Context(), user.ID, reelID)
	}

	_ = app.jsonResponse(w, http.StatusOK, "", map[string]string{"status": "ok"})
}




func (app *application) userHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(userCtx).(*store.User)

	resp := map[string]any{
		"id":         user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"created_at": user.CreatedAt,
	}

	if err := app.jsonResponse(w, http.StatusOK, "", resp); err != nil {
		app.internalServerError(w, r, err)
	}
}
