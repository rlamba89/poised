package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
)

// S3 keeps the files in the country deployment's bucket (STORAGE=s3; FILES_BUCKET, A-20), on AWS
// from S53. The bucket is private: the browser uploads with a presigned POST whose policy pins the
// key, the type and the size (1 byte to MaxSize), and downloads with a presigned GET that S3 serves
// from its own domain as an attachment (A-14).
type S3 struct {
	Bucket  string
	Client  S3Client
	Presign S3Presigner
}

// S3Client is the part of *s3.Client S3 uses.
type S3Client interface {
	HeadObject(ctx context.Context, in *s3.HeadObjectInput, opts ...func(*s3.Options)) (*s3.HeadObjectOutput, error)
	GetObject(ctx context.Context, in *s3.GetObjectInput, opts ...func(*s3.Options)) (*s3.GetObjectOutput, error)
	DeleteObject(ctx context.Context, in *s3.DeleteObjectInput, opts ...func(*s3.Options)) (*s3.DeleteObjectOutput, error)
	CopyObject(ctx context.Context, in *s3.CopyObjectInput, opts ...func(*s3.Options)) (*s3.CopyObjectOutput, error)
	PutObject(ctx context.Context, in *s3.PutObjectInput, opts ...func(*s3.Options)) (*s3.PutObjectOutput, error)
	ListObjectsV2(ctx context.Context, in *s3.ListObjectsV2Input, opts ...func(*s3.Options)) (*s3.ListObjectsV2Output, error)
}

// S3Presigner is the part of *s3.PresignClient S3 uses.
type S3Presigner interface {
	PresignPostObject(ctx context.Context, in *s3.PutObjectInput, opts ...func(*s3.PresignPostOptions)) (*s3.PresignedPostRequest, error)
	PresignGetObject(ctx context.Context, in *s3.GetObjectInput, opts ...func(*s3.PresignOptions)) (*v4.PresignedHTTPRequest, error)
}

// NewS3 is the bucket through the AWS SDK, in the function's own region and role. A response's
// checksum is checked only when asked (never): Head reads only the first bytes, which S3 can't
// checksum, and the SDK would log a line for each read (seen on QA, S53).
func NewS3(cfg aws.Config, bucket string) *S3 {
	c := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired
	})
	return &S3{Bucket: bucket, Client: c, Presign: s3.NewPresignClient(c)}
}

// uploadConditions are the policy's rules beyond the bucket and key (which the SDK adds): the
// Content-Type the form must send, and the file's size.
func uploadConditions(u Upload) []any {
	return []any{
		map[string]string{"Content-Type": u.ContentType},
		[]any{"content-length-range", 1, u.MaxSize},
	}
}

func (b *S3) SignUpload(ctx context.Context, u Upload) (Form, error) {
	req, err := b.Presign.PresignPostObject(ctx, &s3.PutObjectInput{Bucket: aws.String(b.Bucket), Key: aws.String(u.Key)},
		func(o *s3.PresignPostOptions) {
			o.Expires = u.Expires
			o.Conditions = uploadConditions(u)
		})
	if err != nil {
		return Form{}, err
	}
	fields := map[string]string{"Content-Type": u.ContentType}
	for k, v := range req.Values {
		fields[k] = v
	}
	return Form{URL: req.URL, Fields: fields}, nil
}

func (b *S3) Head(ctx context.Context, key string, n int) (Object, error) {
	h, err := b.Client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(b.Bucket), Key: aws.String(key)})
	if isNotFound(err) {
		return Object{}, ErrNotFound
	}
	if err != nil {
		return Object{}, err
	}
	o := Object{Size: aws.ToInt64(h.ContentLength), ContentType: aws.ToString(h.ContentType)}
	if o.Size == 0 || n <= 0 {
		return o, nil
	}
	g, err := b.Client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(b.Bucket), Key: aws.String(key),
		Range: aws.String(fmt.Sprintf("bytes=0-%d", n-1))})
	if isNotFound(err) {
		return Object{}, ErrNotFound
	}
	if err != nil {
		return Object{}, err
	}
	defer g.Body.Close()
	o.Head, err = io.ReadAll(io.LimitReader(g.Body, int64(n)))
	return o, err
}

func (b *S3) SignDownload(ctx context.Context, key, name string, expires time.Duration) (string, error) {
	req, err := b.Presign.PresignGetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(b.Bucket), Key: aws.String(key),
		ResponseContentDisposition: aws.String(Attachment(name))},
		s3.WithPresignExpires(expires))
	if err != nil {
		return "", err
	}
	return req.URL, nil
}

// Move copies the object within the bucket (its type and metadata with it), never over an object
// already at the final key (If-None-Match: *; S3 answers 412), then deletes the original. Once the
// copy is made the move is done: a failed delete of the staging object is only logged, and S53's
// lifecycle rule on uploads/ expires it (S50 verification 2).
func (b *S3) Move(ctx context.Context, from, to string) error {
	_, err := b.Client.CopyObject(ctx, &s3.CopyObjectInput{Bucket: aws.String(b.Bucket), Key: aws.String(to),
		CopySource: aws.String(url.PathEscape(b.Bucket) + "/" + escapeKey(from)), IfNoneMatch: aws.String("*")})
	if isNotFound(err) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if err := b.Delete(ctx, from); err != nil {
		log.Printf("storage: the staging copy wasn't deleted after the move (the bucket's rule expires it): %v", err)
	}
	return nil
}

// escapeKey URL-encodes each part of a key for CopySource, keeping the slashes.
func escapeKey(key string) string {
	parts := strings.Split(key, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

// Put writes the object with its length, so the SDK sends it as it reads it rather than holding
// the whole export in memory (the audit log's export is written from a temporary file, S64).
func (b *S3) Put(ctx context.Context, key, contentType string, size int64, body io.Reader) error {
	_, err := b.Client.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(b.Bucket), Key: aws.String(key),
		ContentType: aws.String(contentType), ContentLength: aws.Int64(size), Body: body})
	return err
}

// List pages the bucket with StartAfter, which is S3's own "after this key", so the housekeeping
// walks it the same way whatever the store (S64).
func (b *S3) List(ctx context.Context, prefix, after string, max int) ([]Entry, error) {
	in := &s3.ListObjectsV2Input{Bucket: aws.String(b.Bucket), MaxKeys: aws.Int32(int32(max))}
	if prefix != "" {
		in.Prefix = aws.String(prefix)
	}
	if after != "" {
		in.StartAfter = aws.String(after)
	}
	out, err := b.Client.ListObjectsV2(ctx, in)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(out.Contents))
	for _, o := range out.Contents {
		entries = append(entries, Entry{Key: aws.ToString(o.Key), Size: aws.ToInt64(o.Size), Modified: aws.ToTime(o.LastModified)})
	}
	return entries, nil
}

func (b *S3) Delete(ctx context.Context, key string) error {
	_, err := b.Client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(b.Bucket), Key: aws.String(key)})
	return err
}

// isNotFound: HeadObject answers a missing key with NotFound, GetObject with NoSuchKey.
func isNotFound(err error) bool {
	var api smithy.APIError
	if errors.As(err, &api) {
		switch api.ErrorCode() {
		case "NotFound", "NoSuchKey":
			return true
		}
	}
	return false
}
