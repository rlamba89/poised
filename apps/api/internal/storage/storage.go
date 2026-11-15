// Package storage keeps the episodes' files (plan C8, session S50): on AWS in an S3 bucket (S3,
// from S53), locally in a folder (Local; S50 answers 1), and in the integration tests in memory
// (Recorder). The API never passes a file's bytes through itself: the browser uploads straight to
// storage with a signed form (a presigned POST on S3) and downloads with a short-lived signed link,
// always as an attachment, so a file is never shown inside our site (A-14).
//
// Keys come from files.Key ({org_id}/{episode_id}/{uuid}); the rules (types, size) are package
// files'. Storage only signs, reads the first bytes, and deletes.
package storage

import (
	"context"
	"errors"
	"mime"
	"time"
)

// Storage is where the files are.
type Storage interface {
	// SignUpload is a form the browser posts one file with: to Form.URL, multipart, with
	// Form.Fields first and the file last (as the field "file"). Storage itself refuses it once
	// expired, for another key, another Content-Type, or a size outside 1 to MaxSize bytes.
	SignUpload(ctx context.Context, u Upload) (Form, error)
	// Head is the object's size, its stored type and its first n bytes (fewer if it's smaller).
	// ErrNotFound: nothing was uploaded there.
	Head(ctx context.Context, key string, n int) (Object, error)
	// SignDownload is a link that downloads the object for a short time, as an attachment named name.
	SignDownload(ctx context.Context, key, name string, expires time.Duration) (string, error)
	// Move moves an object to another key, with its type: a checked upload from its staging key to
	// its final one. ErrNotFound: nothing at from. An object already at to is an error (never replaced).
	Move(ctx context.Context, from, to string) error
	// Delete removes the object (a refused upload). No object is no error.
	Delete(ctx context.Context, key string) error
}

// Upload is what an upload form allows.
type Upload struct {
	Key         string
	ContentType string
	MaxSize     int64
	Expires     time.Duration
}

// Form is a signed upload form.
type Form struct {
	URL    string            `json:"url"`
	Fields map[string]string `json:"fields"`
}

// Object is what Head reads.
type Object struct {
	Size        int64
	ContentType string
	Head        []byte
}

// ErrNotFound: no object at that key.
var ErrNotFound = errors.New("storage: no such object")

// Attachment is the Content-Disposition every download is sent with: an attachment, under the
// file's own name (RFC 2231 encoding for a name that isn't plain ASCII).
func Attachment(name string) string {
	if v := mime.FormatMediaType("attachment", map[string]string{"filename": name}); v != "" {
		return v
	}
	return "attachment"
}
