# Local dev: `docker compose up -d db`, `make migrate seed`, `make dev`.
-include .env
export

API := apps/api
GOOSE := cd $(API) && go tool goose -dir db/migrations postgres "$(DATABASE_URL)"

.PHONY: dev evaluate staff-api patient-api test test-integration e2e-setup e2e lint db-up migrate migrate-down seed sqlc platform-admin \
	build-lambdas infra-test synth aws-setup deploy-stacks deploy-web aws-db deploy-qa destroy-stacks logic-check \
	deploy-pipeline destroy-pipeline qa-users qa-clean qa-code qa-password e2e-users aws-platform-admin \
	test-recipients test-recipients-verify test-recipients-status test-recipients-off run-sessions

node_modules: package-lock.json
	npm install
	@touch node_modules

.env:
	cp .env.example .env

# Runs the Go API (every route, with the dev login), the web app (Vite) and the evaluate service
# (S41: works out a sent HQ's results and the publish checks, at EVALUATE_URL, default
# http://127.0.0.1:8090) together; Ctrl-C stops all three.
dev: node_modules .env
	@trap 'kill 0' INT TERM EXIT; \
	(cd $(API) && DEV_LOGIN=true go run ./cmd/api) & \
	npm run dev -w apps/web & \
	npm run evaluate & \
	wait

# The evaluate service alone (S41), e.g. after stopping it to try what happens when it's down.
evaluate: node_modules
	npm run evaluate

# One API function alone, as it runs on AWS (plan F3, D-4): the patient's link only, or the
# staff routes only (with the dev login). ADDR is where it listens (default :8081), so it can
# run beside make dev, e.g. `make patient-api` then `curl localhost:8081/api/health`.
ADDR ?= :8081
patient-api: .env
	cd $(API) && API_ADDR=$(ADDR) go run ./cmd/patient-api

staff-api: .env
	cd $(API) && API_ADDR=$(ADDR) DEV_LOGIN=true go run ./cmd/staff-api

# The pipeline starts its own Postgres and runs `make test-integration DB_UP=` (infra/pipeline_stack.py).
DB_UP ?= docker compose up -d --wait db
db-up:
	$(DB_UP)

# Waits up to 30s for the compose database, which starts slower than `up -d` returns.
migrate: .env
	@for i in $$(seq 30); do docker compose exec -T db pg_isready -U sj >/dev/null 2>&1 && break; sleep 1; done
	$(GOOSE) up

migrate-down: .env
	$(GOOSE) down

seed: .env
	cd $(API) && go run ./cmd/seed

# Adds a superadmin by hand (A-21), e.g. make platform-admin EMAIL=you@example.org NAME="Your Name".
# Run it once per environment; running it again changes nothing.
platform-admin: .env
	@test -n "$(EMAIL)" || (echo 'Usage: make platform-admin EMAIL=you@example.org [NAME="Your Name"]' && exit 2)
	cd $(API) && go run ./cmd/platform-admin add "$(EMAIL)" "$(NAME)"

sqlc:
	cd $(API) && go tool sqlc generate -f db/sqlc.yaml

test: node_modules infra/.venv
	cd $(API) && go test ./...
	npm test --workspaces --if-present
	cd infra && .venv/bin/pytest -q
	python3 -m unittest discover -s tools/conductor -q
	node --test tools/logic-check/*.test.mjs

# Runs work sessions with no one watching (tools/conductor): a fresh `claude -p` for every builder,
# tester and verifier, the app restarted before each test round, stalls and crashes retried. It
# stops only for Rahul's answers or a limit (6 test reports, 3 verifications); run it again to carry
# on. BROWSER names the Claude in Chrome browser when more than one is connected.
#   make run-sessions FROM=S58 [TO=S59] [BROWSER=trk]
run-sessions:
	python3 tools/conductor/conductor.py $(FROM) $(TO) $(if $(BROWSER),--browser $(BROWSER))

# The release check (S66; OPS-04, NFR-14): every published and draft HQ's saved test cases, and the
# shared evaluate fixtures, run on the last release's build of packages/clinical and on this one. It
# names every HQ whose result differs (trust, HQ, case, before, after) and exits non-zero on a
# difference nobody has signed off in tools/logic-check/accepted.json. AGAINST names the build that
# is live (a tag, a branch or a commit; the default is the last commit, so an uncommitted change to
# a rule shows up at once):
#   make logic-check                      this working tree against the last commit
#   make logic-check AGAINST=v1.4.0       against the build that is live
#   make logic-check ARGS=--json          the same, as JSON
# It reads the database (DATABASE_URL, apps/api/cmd/logic-cases) and changes nothing.
# The script exits 1 on a difference nobody signed off and 2 when it couldn't run, but make turns
# any recipe failure into its own exit 2, so the last line says which it was (S66 test report 1).
AGAINST ?= HEAD
logic-check: node_modules .env
	@AGAINST=$(AGAINST) node tools/logic-check/logic-check.mjs $(ARGS) || { c=$$?; \
	  echo "logic-check exited $$c (1 = a difference nobody has signed off, 2 = it couldn't run)"; exit $$c; }

# API → database tests (-tags integration, apps/api/internal/apitest). Each test gets its own
# database, copied from a template that every migration is run into first.
TEST_DATABASE_URL ?= postgres://sj:sj@localhost:5432/postgres?sslmode=disable
test-integration: .env db-up
	cd $(API) && go test -tags integration -count=1 ./...

# End-to-end journeys (e2e/, Playwright + pytest). e2e-setup makes e2e/.venv with Python 3.12+
# (PYTHON names it), installs the pinned requirements, then Chromium, WebKit and Firefox (S67).
PYTHON ?= python3.12
e2e-setup:
	@$(PYTHON) -c 'import sys; sys.exit(0 if sys.version_info >= (3, 12) else "e2e needs Python 3.12+; run: make e2e-setup PYTHON=<path to python3.12+>")'
	$(PYTHON) -m venv e2e/.venv
	e2e/.venv/bin/pip install -q -r e2e/requirements.txt
	e2e/.venv/bin/playwright install chromium webkit firefox

# Runs the journeys headless against E2E_BASE_URL (default http://localhost:3000), so `make dev`
# must be running. Extra pytest options go in ARGS, e.g. make e2e ARGS="--headed --slowmo 300".
e2e:
	cd e2e && .venv/bin/pytest $(ARGS)

# The integration tag adds the integration test files to the vet.
lint: node_modules
	cd $(API) && go vet -tags integration ./...
	npm run lint --workspaces --if-present

# --- AWS (plans F3/F4, S06): see infra/README.md -------------------------------------------
# ENV names an entry in infra/countries.py. PROFILE names the AWS CLI profile to use, e.g.
#   make aws-setup PROFILE=AdministratorAccess-026090536258
# and wins over AWS_PROFILE from .env or the shell. Every script prints the profile and account,
# and refuses to run if they aren't the entry's account.
ENV ?= uk-qa
PROFILE ?=
AWS_ENV = $(if $(PROFILE),AWS_PROFILE=$(PROFILE))
AWS_CDK_VERSION := 2.1145.0
AWS_CDK := cd infra && $(AWS_ENV) npx --yes aws-cdk@$(AWS_CDK_VERSION)

# The Lambdas: the Go ones (provided.al2023, arm64) in apps/api/dist/<fn>/bootstrap, and the
# evaluate Lambda (S45; Node, one esbuild bundle of packages/clinical) in apps/api/dist/evaluate/index.js.
build-lambdas: node_modules
	@for fn in staff-api patient-api jobs; do \
		echo "build-lambdas: $$fn"; \
		(cd $(API) && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -trimpath \
			-ldflags='-s -w' -o dist/$$fn/bootstrap ./cmd/$$fn) || exit 1; \
	done
	@echo "build-lambdas: evaluate"
	cd apps/evaluate && node build.mjs --lambda $(CURDIR)/$(API)/dist/evaluate

# The CDK app's Python (pinned in infra/requirements.txt), with PYTHON as for e2e-setup.
infra/.venv: infra/requirements.txt
	$(PYTHON) -m venv infra/.venv
	infra/.venv/bin/pip install -q -r infra/requirements.txt
	@touch infra/.venv

# The CDK tests alone (make test runs them too): no AWS account needed.
infra-test: infra/.venv
	cd infra && .venv/bin/pytest -q

synth: infra/.venv build-lambdas
	$(AWS_CDK) synth --quiet

# Once per account and region (and safe to repeat): CDK bootstrap, then the database URL and the
# budget alarm's address into SSM, e.g.
#   make aws-setup PROFILE=<profile> NEON_DATABASE_URL='postgres://…' ALERT_EMAIL=you@example.org
aws-setup: infra/.venv
	$(AWS_ENV) infra/scripts/aws-setup.sh $(ENV)

# The environment's ApiStack and WebStack, by hand (the pipeline does this on a push).
deploy-stacks: infra/.venv build-lambdas
	$(AWS_ENV) infra/scripts/check-account.sh $(ENV)
	$(AWS_CDK) deploy 'pipeline/$(ENV)/*' --require-approval never

# The migrations and the (idempotent) seed, against the environment's database.
aws-db: infra/.venv
	$(AWS_ENV) infra/scripts/db.sh $(ENV)

# The web app: a production build, uploaded to Amplify.
deploy-web: node_modules infra/.venv
	npm run build -w apps/web
	$(AWS_ENV) infra/scripts/deploy-web.sh $(ENV)

# QA's test users (S12, cmd/qa-users): the seed's staff get sign-ins with known passwords and
# authenticator secrets, kept in SSM (the pipeline does this after each seed). Then, for a tester:
#   make qa-code WHO='Cara Clinician'       the authenticator's current 6-digit code
#   make qa-password WHO='Cara Clinician'   copies the password to the clipboard (never printed)
qa-users: infra/.venv
	$(AWS_ENV) infra/scripts/qa-users.sh $(ENV) setup

# What the journeys left in QA's database, by their names' own stamp (cmd/qa-clean): this only says
# what would go. The pipeline removes it before each run of the journeys.
qa-clean: infra/.venv
	$(AWS_ENV) infra/scripts/qa-clean.sh $(ENV)

qa-code: infra/.venv
	@test -n "$(WHO)" || (echo "Usage: make qa-code WHO='Cara Clinician' (a name or an email)" && exit 2)
	$(AWS_ENV) infra/scripts/qa-users.sh $(ENV) code "$(WHO)"

qa-password: infra/.venv
	@test -n "$(WHO)" || (echo "Usage: make qa-password WHO='Cara Clinician' (a name or an email)" && exit 2)
	$(AWS_ENV) infra/scripts/qa-users.sh $(ENV) password "$(WHO)"

# The test users' sign-ins into e2e/.qa-users.json (gitignored), to run the journeys against QA:
#   make e2e-users PROFILE=… && make e2e E2E_BASE_URL=<QA's address>
e2e-users: infra/.venv
	$(AWS_ENV) infra/scripts/e2e-users.sh $(ENV)

# A superadmin in an AWS environment (A-21): the account, the platform_admins row and the staff
# pool's user, who gets Cognito's invitation email, e.g.
#   make aws-platform-admin PROFILE=… EMAIL=you@example.org NAME="Your Name"
aws-platform-admin: infra/.venv
	@test -n "$(EMAIL)" || (echo 'Usage: make aws-platform-admin EMAIL=you@example.org [NAME="Your Name"]' && exit 2)
	$(AWS_ENV) infra/scripts/platform-admin.sh $(ENV) "$(EMAIL)" "$(NAME)"

# QA's test recipients (S17): the only people QA really texts and emails (it captures everything
# too). Their contacts go only into SSM and AWS's sandbox verifications, never the repo:
#   make test-recipients PROFILE=… TEST_RECIPIENTS='<+44… mobile>,<email>'   store, start verifying
#   make test-recipients-verify PROFILE=… CODE=<the code the mobile got>
#   make test-recipients-status PROFILE=…
#   make test-recipients-off PROFILE=…      QA really sends to no one
test-recipients: infra/.venv
	@$(AWS_ENV) infra/scripts/test-recipients.sh $(ENV) set

test-recipients-verify: infra/.venv
	@$(AWS_ENV) infra/scripts/test-recipients.sh $(ENV) verify-sms

test-recipients-status: infra/.venv
	@$(AWS_ENV) infra/scripts/test-recipients.sh $(ENV) status

test-recipients-off: infra/.venv
	@$(AWS_ENV) infra/scripts/test-recipients.sh $(ENV) off

# Everything, in order (after make aws-setup).
deploy-qa: deploy-stacks aws-db qa-users deploy-web

# Deletes the environment's stacks (the database, in Neon, and SSM's values are kept).
destroy-stacks: infra/.venv
	$(AWS_ENV) infra/scripts/check-account.sh $(ENV)
	$(AWS_CDK) destroy 'pipeline/$(ENV)/*' --force

# The pipeline (plan F4 Step 2), once: after this it updates itself on every push. Its GitHub
# connection starts Pending until it's approved in the console (infra/README.md).
deploy-pipeline: infra/.venv build-lambdas
	$(AWS_ENV) infra/scripts/check-account.sh pipeline
	$(AWS_CDK) deploy pipeline --require-approval never

# Deletes the pipeline, its connection and its buckets (not the environments it deployed).
destroy-pipeline: infra/.venv
	$(AWS_ENV) infra/scripts/check-account.sh pipeline
	$(AWS_CDK) destroy pipeline --force
