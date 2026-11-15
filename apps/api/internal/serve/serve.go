// Package serve starts one of the API's servers: config, database pool, router, listen.
// cmd/api (every route, for local dev), cmd/staff-api and cmd/patient-api all use it.
//
// The servers keep no state in memory and never touch local disk (but for the local file store,
// STORAGE=local, which config refuses on AWS), so the same router runs on AWS Lambda (D-4): when AWS_LAMBDA_FUNCTION_NAME is set, Main hands it to the Lambda adapter
// (lambda.go) instead of listening, after fetching its secrets from AWS (config.Resolve).
package serve

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	lambdasdk "github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/pinpointsmsvoicev2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rlamba89/poised/apps/api/internal/cognito"
	"github.com/rlamba89/poised/apps/api/internal/config"
	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/evaluate"
	"github.com/rlamba89/poised/apps/api/internal/httpapi"
	"github.com/rlamba89/poised/apps/api/internal/jobs"
	"github.com/rlamba89/poised/apps/api/internal/messaging"
	"github.com/rlamba89/poised/apps/api/internal/storage"
)

// Setup is what every entry point needs (the API's servers and cmd/jobs): the config, fetched
// from AWS where it names values there, the database pool, the senders and the staff user pool.
// Any failure stops the process. name is for the log.
func Setup(ctx context.Context, name string) httpapi.Deps {
	getenv, err := config.Resolve(ctx, os.Getenv, &awsSecrets{}) // AWS only when a value is named there
	if err != nil {
		log.Fatalf("%s: %v", name, err)
	}
	cfg, err := config.Load(getenv)
	if err != nil {
		log.Fatalf("%s: %v", name, err)
	}
	poolCfg, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("%s: db: the database URL is not valid", name) // never print it: it holds the password
	}
	if OnLambda() {
		// One request at a time per Lambda instance (plan F3 Step 3). Idle connections are
		// dropped soon, since a frozen instance can't keep them alive; pgxpool pings a
		// connection that has been idle before reusing it.
		poolCfg.MaxConns = 2
		poolCfg.MaxConnIdleTime = time.Minute
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		log.Fatalf("%s: db: %v", name, err)
	}
	sms, email, err := senders(ctx, cfg, pool)
	if err != nil {
		log.Fatalf("%s: messaging: %v", name, err)
	}
	// The staff user pool (S12): on AWS, and locally only if STAFF_POOL_* are set; otherwise the
	// stand-in that only logs, and staff use the dev login.
	var userPool cognito.Client = cognito.Local{}
	if c := cfg.Cognito; c.Enabled() {
		userPool = &cognito.AWS{PoolID: c.UserPoolID, ClientID: c.ClientID, Domain: c.Domain, RedirectURI: c.RedirectURI}
	}
	evaluator, err := Evaluator(ctx, cfg, NewLambdaClient)
	if err != nil {
		log.Fatalf("%s: evaluate: %v", name, err)
	}
	store, err := Storage(ctx, cfg)
	if err != nil {
		log.Fatalf("%s: storage: %v", name, err)
	}
	return httpapi.Deps{Pool: pool, Config: cfg, Cognito: userPool, SMS: sms, Email: email, Evaluator: evaluator, Storage: store}
}

// Storage is where the files are kept, as STORAGE says (S50): the bucket FILES_BUCKET names, in the
// function's own region and role; or, locally, the folder FILES_DIR, its links signed with a key
// made from TOKEN_SECRET.
func Storage(ctx context.Context, cfg config.Config) (storage.Storage, error) {
	if cfg.Storage == config.StorageS3 {
		awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
		if err != nil {
			return nil, err
		}
		return storage.NewS3(awsCfg, cfg.FilesBucket), nil
	}
	dir, err := filepath.Abs(cfg.FilesDir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	key := sha256.Sum256([]byte("preopsis local file store\n" + cfg.TokenSecret))
	return &storage.Local{Dir: dir, Secret: key[:], Prefix: storage.LocalPrefix}, nil
}

// storageMode describes STORAGE for the start-up log.
func storageMode(cfg config.Config) string {
	if cfg.Storage == config.StorageS3 {
		return "bucket " + cfg.FilesBucket
	}
	return "local folder " + cfg.FilesDir
}

// Evaluator is the evaluate service as the config says: the evaluate Lambda on AWS
// (EVALUATE_FUNCTION, S45), its client made by newClient; else npm run evaluate's address
// (EVALUATE_URL, S41).
func Evaluator(ctx context.Context, cfg config.Config, newClient func(context.Context) (evaluate.LambdaClient, error)) (evaluate.Evaluator, error) {
	if cfg.EvaluateFunction == "" {
		return evaluate.HTTP{URL: cfg.EvaluateURL}, nil
	}
	client, err := newClient(ctx)
	if err != nil {
		return nil, err
	}
	return evaluate.Lambda{Client: client, Function: cfg.EvaluateFunction}, nil
}

// NewLambdaClient is the AWS SDK's Lambda client, in the function's own region and role.
func NewLambdaClient(ctx context.Context) (evaluate.LambdaClient, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}
	return lambdasdk.NewFromConfig(awsCfg), nil
}

// senders are the patients' texts and emails as MESSAGING says (S17): captured in sent_messages;
// sent with SES and End User Messaging SMS; or captured and also sent to QA's test recipients.
func senders(ctx context.Context, cfg config.Config, pool *pgxpool.Pool) (messaging.SMS, messaging.Email, error) {
	capture := messaging.Capture{DB: db.New(pool)}
	s := cfg.Sending
	if !s.Enabled() {
		return capture, capture, nil
	}
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx) // the function's own region and role
	if err != nil {
		return nil, nil, err
	}
	email := messaging.SES{Client: sesv2.NewFromConfig(awsCfg), From: s.EmailFrom, ConfigurationSet: s.SESConfigurationSet}
	sms := messaging.SMSAWS{Client: pinpointsmsvoicev2.NewFromConfig(awsCfg), ConfigurationSet: s.SMSConfigurationSet, SenderID: s.SMSSenderID}
	if cfg.Messaging == config.MessagingSend {
		return sms, email, nil
	}
	both := messaging.TestRecipients{Capture: capture, SMS: sms, Email: email, Allowed: cfg.TestRecipients}
	return both, both, nil
}

// messagingMode describes MESSAGING for the start-up log, without any contact.
func messagingMode(cfg config.Config) string {
	if n := len(cfg.TestRecipients); n > 0 {
		return fmt.Sprintf("%s, and sent to %d test recipients", cfg.Messaging, n)
	}
	return cfg.Messaging
}

// evaluateMode describes where the evaluate service is, for the start-up log.
func evaluateMode(cfg config.Config) string {
	if cfg.EvaluateFunction != "" {
		return "Lambda " + cfg.EvaluateFunction
	}
	return cfg.EvaluateURL
}

// Main runs the router built by router until the server fails. name is for the log. With
// jobsTimer (cmd/api only) it also runs the scheduled jobs every minute, unless JOBS_TIMER=false
// (S16): on AWS a schedule runs the jobs Lambda instead (S17).
func Main(name string, router func(httpapi.Deps) http.Handler, jobsTimer bool) {
	deps := Setup(context.Background(), name)
	defer deps.Pool.Close()
	cfg, isLambda := deps.Config, OnLambda()
	handler := router(deps)
	devLogin, timer := "off", "off"
	if cfg.DevLogin {
		devLogin = "on"
	}
	if cfg.Cognito.Enabled() {
		devLogin += ", Cognito sign-in on"
	}
	if isLambda {
		log.Printf("%s on Lambda (dev login %s, messaging %s, locale %s, time zone %s, forwarded hops %d, evaluate %s, files %s)",
			name, devLogin, messagingMode(cfg), cfg.Country.Locale, cfg.Country.TimeZone, cfg.ForwardedHops, evaluateMode(cfg), storageMode(cfg))
		lambda.Start(Lambda(handler, cfg.ForwardedHops))
		return
	}
	srv := &http.Server{Addr: cfg.Addr, Handler: clientAddr(handler, cfg.ForwardedHops)}
	if jobsTimer && cfg.JobsTimer {
		timer = "every " + jobs.TimerInterval.String()
		// Testers' clock offset applies only where messages are captured (local and QA).
		go httpapi.NewJobsRunner(deps).Every(context.Background(), jobs.TimerInterval, cfg.Messaging == config.MessagingCapture)
	}
	log.Printf("%s listening on %s (dev login %s, messaging %s, jobs timer %s, locale %s, time zone %s, files %s)",
		name, cfg.Addr, devLogin, messagingMode(cfg), timer, cfg.Country.Locale, cfg.Country.TimeZone, storageMode(cfg))
	log.Fatal(srv.ListenAndServe())
}
