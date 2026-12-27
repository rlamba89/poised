package storage

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

// testS3 is the bucket with the real SDK's presigner and made-up credentials (no request is sent),
// and fake object calls.
func testS3(client S3Client) *S3 {
	c := s3.New(s3.Options{Region: "xx-test-1", Credentials: aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
		return aws.Credentials{AccessKeyID: "AKIDTEST", SecretAccessKey: "secret"}, nil
	})})
	return &S3{Bucket: "poised-test-files", Client: client, Presign: s3.NewPresignClient(c)}
}

func TestS3UploadPolicy(t *testing.T) {
	b := testS3(nil)
	key := testKey()
	f, err := b.SignUpload(context.Background(), Upload{Key: key, ContentType: "image/png", MaxSize: 25_000_000, Expires: 15 * time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.URL, "poised-test-files") {
		t.Errorf("URL %s isn't the bucket's", f.URL)
	}
	for _, field := range []string{"key", "Content-Type", "policy", "X-Amz-Signature", "X-Amz-Credential", "X-Amz-Algorithm", "X-Amz-Date"} {
		if f.Fields[field] == "" {
			t.Errorf("no %s field: %v", field, f.Fields)
		}
	}
	if f.Fields["key"] != key || f.Fields["Content-Type"] != "image/png" {
		t.Errorf("fields %v", f.Fields)
	}
	raw, err := base64.StdEncoding.DecodeString(f.Fields["policy"])
	if err != nil {
		t.Fatal(err)
	}
	var policy struct {
		Expiration time.Time
		Conditions []any
	}
	if err := json.Unmarshal(raw, &policy); err != nil {
		t.Fatal(err)
	}
	if d := time.Until(policy.Expiration); d < 14*time.Minute || d > 16*time.Minute {
		t.Errorf("expires in %s, want 15m", d)
	}
	want := []any{
		map[string]any{"bucket": "poised-test-files"},
		map[string]any{"Content-Type": "image/png"},
		[]any{"content-length-range", float64(1), float64(25_000_000)},
		map[string]any{"key": key},
	}
	for _, w := range want {
		found := false
		for _, c := range policy.Conditions {
			found = found || reflect.DeepEqual(c, w)
		}
		if !found {
			t.Errorf("no condition %v in %v", w, policy.Conditions)
		}
	}
}

func TestS3DownloadIsAnAttachment(t *testing.T) {
	b := testS3(nil)
	key := testKey()
	link, err := b.SignDownload(context.Background(), key, "my letter.pdf", 5*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("response-content-disposition") != `attachment; filename="my letter.pdf"` || q.Get("X-Amz-Expires") != "300" {
		t.Errorf("link %s", link)
	}
	if !strings.HasSuffix(u.Path, "/"+key) {
		t.Errorf("path %s", u.Path)
	}
}

// fakeS3 answers the object calls from one object, or none.
type fakeS3 struct {
	data       []byte
	ct         string
	ranges     []string
	copies     []string
	gone       bool
	failDelete bool
	// S64: what Put was asked to write, what List was asked for, and what it answers.
	puts     []string
	listed   []string
	listArgs string
}

func (f *fakeS3) PutObject(_ context.Context, in *s3.PutObjectInput, _ ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	body, err := io.ReadAll(in.Body)
	if err != nil {
		return nil, err
	}
	f.puts = append(f.puts, fmt.Sprintf("%s %s %d %s", aws.ToString(in.Key), aws.ToString(in.ContentType),
		aws.ToInt64(in.ContentLength), body))
	return &s3.PutObjectOutput{}, nil
}

func (f *fakeS3) ListObjectsV2(_ context.Context, in *s3.ListObjectsV2Input, _ ...func(*s3.Options)) (*s3.ListObjectsV2Output, error) {
	f.listArgs = fmt.Sprintf("prefix %s after %s max %d", aws.ToString(in.Prefix), aws.ToString(in.StartAfter), aws.ToInt32(in.MaxKeys))
	out := &s3.ListObjectsV2Output{}
	for _, k := range f.listed {
		out.Contents = append(out.Contents, types.Object{Key: aws.String(k), Size: aws.Int64(3), LastModified: aws.Time(time.Now())})
	}
	return out, nil
}

func (f *fakeS3) CopyObject(_ context.Context, in *s3.CopyObjectInput, _ ...func(*s3.Options)) (*s3.CopyObjectOutput, error) {
	f.copies = append(f.copies, aws.ToString(in.CopySource)+" -> "+aws.ToString(in.Key)+" if-none-match "+aws.ToString(in.IfNoneMatch))
	return &s3.CopyObjectOutput{}, nil
}

func (f *fakeS3) HeadObject(_ context.Context, in *s3.HeadObjectInput, _ ...func(*s3.Options)) (*s3.HeadObjectOutput, error) {
	if f.gone {
		return nil, &smithy.GenericAPIError{Code: "NotFound"}
	}
	return &s3.HeadObjectOutput{ContentLength: aws.Int64(int64(len(f.data))), ContentType: aws.String(f.ct)}, nil
}

func (f *fakeS3) GetObject(_ context.Context, in *s3.GetObjectInput, _ ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
	f.ranges = append(f.ranges, aws.ToString(in.Range))
	return &s3.GetObjectOutput{Body: io.NopCloser(strings.NewReader(string(f.data[:min(16, len(f.data))])))}, nil
}

func (f *fakeS3) DeleteObject(context.Context, *s3.DeleteObjectInput, ...func(*s3.Options)) (*s3.DeleteObjectOutput, error) {
	if f.failDelete {
		return nil, &smithy.GenericAPIError{Code: "InternalError"}
	}
	f.gone = true
	return &s3.DeleteObjectOutput{}, nil
}

func TestS3Head(t *testing.T) {
	f := &fakeS3{data: []byte("%PDF-1.7 a made-up letter, longer than sixteen bytes"), ct: "application/pdf"}
	b := testS3(f)
	o, err := b.Head(context.Background(), testKey(), 16)
	if err != nil {
		t.Fatal(err)
	}
	if o.Size != int64(len(f.data)) || o.ContentType != "application/pdf" || string(o.Head) != "%PDF-1.7 a made-" {
		t.Errorf("Head = %+v", o)
	}
	if len(f.ranges) != 1 || f.ranges[0] != "bytes=0-15" {
		t.Errorf("ranges %v", f.ranges)
	}
	if err := b.Delete(context.Background(), "k"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Head(context.Background(), "k", 16); !errors.Is(err, ErrNotFound) {
		t.Errorf("Head of a missing object = %v", err)
	}
}

func TestS3Move(t *testing.T) {
	f := &fakeS3{data: []byte("%PDF-"), ct: "application/pdf"}
	b := testS3(f)
	if err := b.Move(context.Background(), "uploads/a/b/c", "a/b/c"); err != nil {
		t.Fatal(err)
	}
	// The copy never replaces an object at the final key (verification 2, finding 3).
	if len(f.copies) != 1 || f.copies[0] != "poised-test-files/uploads/a/b/c -> a/b/c if-none-match *" || !f.gone {
		t.Errorf("copies %v, deleted %v", f.copies, f.gone)
	}
	// Once copied, the move is done even if the staging delete fails (verification 2, finding 2): the
	// caller must know the final object exists; what's left under uploads/ expires (S53's rule).
	f = &fakeS3{failDelete: true}
	if err := testS3(f).Move(context.Background(), "uploads/a/b/d", "a/b/d"); err != nil {
		t.Errorf("Move with a failed staging delete = %v, want done", err)
	}
}

// Go reads only a file's first bytes, which S3 can't checksum, so the client checks a response's
// checksum only when asked (never): otherwise each read logs the SDK's "no supported checksum"
// line on AWS (seen on QA, S53).
func TestNewS3ChecksumsOnlyWhenAsked(t *testing.T) {
	b := NewS3(aws.Config{Region: "xx-test-1"}, "poised-test-files")
	c, ok := b.Client.(*s3.Client)
	if !ok {
		t.Fatalf("client %T", b.Client)
	}
	if got := c.Options().ResponseChecksumValidation; got != aws.ResponseChecksumValidationWhenRequired {
		t.Errorf("ResponseChecksumValidation = %v", got)
	}
}
