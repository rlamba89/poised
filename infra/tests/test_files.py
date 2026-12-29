"""The files bucket (plan C8, session S53; FIL-03, A-14, A-15, A-20), written first: one private
bucket per country deployment, named in countries.py; the browser posts uploads to it from the web
app's address only and downloads from it with a signed link; only staff-api and patient-api may
put and read its objects, and only they and the jobs Lambda (S64) delete them. No AWS account is needed."""

import dataclasses
import json

import aws_cdk as cdk
from aws_cdk.assertions import Match, Template

import countries
from stage import PoisedStage
from test_stacks import CA_QA, lambda_code, lambda_env, policy_statements, synth  # noqa: F401 (the fixture)

BUCKET = "poised-ca-qa-files-111111111111"


def bucket(t: dict[str, Template]) -> tuple[str, dict]:
    found = t["files"].find_resources("AWS::S3::Bucket")
    assert len(found) == 1, "one files bucket"
    return next(iter(found.items()))


def test_the_bucket_is_named_in_countries_py():
    # A-20: the name comes from the entry (bucket names are global, so the account is in it).
    assert CA_QA.files_bucket == BUCKET
    for env in countries.ENVIRONMENTS:
        assert env.files_bucket == f"poised-{env.name}-files-{env.account}"
        assert 3 <= len(env.files_bucket) <= 63 and env.files_bucket == env.files_bucket.lower()


def test_one_private_encrypted_bucket(lambda_code):
    _, b = bucket(synth(CA_QA, lambda_code))
    props = b["Properties"]
    assert props["BucketName"] == BUCKET
    assert props["PublicAccessBlockConfiguration"] == {
        "BlockPublicAcls": True,
        "BlockPublicPolicy": True,
        "IgnorePublicAcls": True,
        "RestrictPublicBuckets": True,
    }
    # S3-managed keys (KMS is C10's question).
    [rule] = props["BucketEncryption"]["ServerSideEncryptionConfiguration"]
    assert rule["ServerSideEncryptionByDefault"] == {"SSEAlgorithm": "AES256"}
    # No ACLs: the bucket owns every object.
    assert props["OwnershipControls"] == {"Rules": [{"ObjectOwnership": "BucketOwnerEnforced"}]}
    assert "WebsiteConfiguration" not in props


def test_tls_only(lambda_code):
    t = synth(CA_QA, lambda_code)
    policies = t["files"].find_resources("AWS::S3::BucketPolicy")
    assert len(policies) == 1
    [policy] = policies.values()
    statements = policy["Properties"]["PolicyDocument"]["Statement"]
    # The bucket's own policy only refuses plain http: it gives no one access (that's IAM's, below).
    assert all(s["Effect"] == "Deny" for s in statements), statements
    assert any(s.get("Condition") == {"Bool": {"aws:SecureTransport": "false"}} and s["Action"] == "s3:*" for s in statements)


def test_cors_lets_only_the_web_app_post_and_download(lambda_code):
    _, b = bucket(synth(CA_QA, lambda_code))
    [rule] = b["Properties"]["CorsConfiguration"]["CorsRules"]
    assert sorted(rule["AllowedMethods"]) == ["GET", "POST"]
    # Amplify's own address until there's a domain: https://main.<the app's default domain>.
    [origin] = rule["AllowedOrigins"]
    assert "https://main." in json.dumps(origin)
    assert "*" not in json.dumps(origin)
    assert "AllowedHeaders" not in rule  # the upload sends none of its own


def test_cors_uses_a_fixed_web_address(lambda_code):
    _, b = bucket(synth(dataclasses.replace(CA_QA, app_url="https://ca.example.test"), lambda_code))
    [rule] = b["Properties"]["CorsConfiguration"]["CorsRules"]
    assert rule["AllowedOrigins"] == ["https://ca.example.test"]


def test_uploads_never_recorded_expire_after_a_day(lambda_code):
    # Rahul, 18 Nov (S53 answers 1): only the staging prefix (files.StagingKey, uploads/…); a
    # recorded file is never expired here (retention is C10's, S64's episode_tombstones).
    _, b = bucket(synth(CA_QA, lambda_code))
    rules = {r["Prefix"]: r for r in b["Properties"]["LifecycleConfiguration"]["Rules"]}
    rule = rules["uploads/"]
    assert rule["Status"] == "Enabled"
    assert rule["ExpirationInDays"] == 1
    assert set(rule) <= {"Id", "Status", "Prefix", "ExpirationInDays"}, rule


def test_the_audit_logs_exports_go_after_a_day(lambda_code):
    # S64 (NFR-07): the audit log's export is written by the API under storage.ExportPrefix and
    # downloaded with a five-minute link. It holds patients' names, so it is never kept longer than
    # a day; a local store's own exports are cleared by the daily housekeeping job instead.
    _, b = bucket(synth(CA_QA, lambda_code))
    rules = {r["Prefix"]: r for r in b["Properties"]["LifecycleConfiguration"]["Rules"]}
    rule = rules["exports/"]
    assert rule["Status"] == "Enabled"
    assert rule["ExpirationInDays"] == 1
    assert set(rule) <= {"Id", "Status", "Prefix", "ExpirationInDays"}, rule


def test_qa_deletes_its_bucket_with_the_stack_and_a_real_stage_keeps_it(lambda_code):
    _, b = bucket(synth(CA_QA, lambda_code))
    assert b["DeletionPolicy"] == "Delete"  # emptied by hand first (infra/README.md)
    real = dataclasses.replace(CA_QA, name="ca-production", stage="production", messaging="send")
    _, b = bucket(synth(real, lambda_code))
    assert b["DeletionPolicy"] == "Retain"
    assert b["UpdateReplacePolicy"] == "Retain"


def test_the_go_functions_are_told_the_bucket(lambda_code):
    t = synth(CA_QA, lambda_code)
    # The jobs Lambda too: its retention and housekeeping jobs delete files (S64).
    for fn in ("staff-api", "patient-api", "jobs"):
        env = lambda_env(t, f"poised-ca-qa-{fn}")["Environment"]["Variables"]
        assert env["STORAGE"] == "s3"
        assert env["FILES_BUCKET"] == BUCKET
        assert "FILES_DIR" not in env


def s3_grants(t: dict[str, Template]) -> list[tuple[str, list[str], str, dict]]:
    """(stack, the roles, the actions, the resources) of every IAM statement naming s3."""
    out = []
    for stack, tpl in t.items():
        for p in tpl.find_resources("AWS::IAM::Policy").values():
            roles = [json.dumps(r) for r in p["Properties"]["Roles"]]
            for s in p["Properties"]["PolicyDocument"]["Statement"]:
                actions = s["Action"] if isinstance(s["Action"], list) else [s["Action"]]
                if any(a.startswith("s3:") for a in actions):
                    out.append((stack, roles, actions, s["Resource"]))
    return out


def test_each_function_may_do_only_what_it_needs_with_the_bucket(lambda_code):
    t = synth(CA_QA, lambda_code)
    allowed: dict[str, set[str]] = {}
    for stack, roles, actions, resources in s3_grants(t):
        assert stack == "files", f"{stack} grants s3"
        for role in roles:
            [fn] = [f for f in ("staffapi", "patientapi", "jobs") if f in role.lower().replace("-", "")]
            allowed.setdefault(fn, set()).update(actions)
        r = json.dumps(resources)
        assert "*" not in r.replace('/*"', '"'), r  # the bucket and its objects, nothing wider
        if actions == ["s3:ListBucket"]:
            assert "/*" not in r
        else:
            assert r.count("/*") == 1
    # The APIs: put (the presigned POST and the move's copy), get (Head, the first bytes, the signed
    # download), delete (a refused upload, the move); ListBucket only so a missing object is a 404,
    # not a 403 (S3 hides whether a key exists from a caller who can't list).
    api = {"s3:DeleteObject", "s3:GetObject", "s3:ListBucket", "s3:PutObject"}
    # The jobs (S64): retention deletes a deleted episode's files, housekeeping lists the bucket and
    # deletes what nothing names. They never read or write a file.
    assert allowed == {"staffapi": api, "patientapi": api, "jobs": {"s3:DeleteObject", "s3:ListBucket"}}


def test_nothing_else_names_the_bucket(lambda_code):
    t = synth(CA_QA, lambda_code)
    # The Go functions get its name; the web app, the auth stack and the evaluate Lambda don't.
    assert BUCKET not in json.dumps(t["web"].to_json())
    assert BUCKET not in json.dumps(t["auth"].to_json())
    fns = t["api"].find_resources("AWS::Lambda::Function", {"Properties": {"FunctionName": "poised-ca-qa-evaluate"}})
    assert BUCKET not in json.dumps(fns)
    # No automatic emptying: that would be one more function with the right to delete objects.
    t["files"].resource_count_is("AWS::Lambda::Function", 0)
    assert not t["files"].find_resources("Custom::S3AutoDeleteObjects")


def test_the_files_stack_comes_after_the_web_and_api_stacks(lambda_code):
    app = cdk.App()
    stage = PoisedStage(app, CA_QA, lambda_code=str(lambda_code))
    assert stage.files.stack_name == "poised-ca-qa-files"
    files = Template.from_stack(stage.files)  # synthesises the stage, which works out the order
    deps = {s.stack_name for s in stage.files.dependencies}
    assert {"poised-ca-qa-api", "poised-ca-qa-web"} <= deps
    assert stage.files not in stage.api.dependencies and stage.files not in stage.web.dependencies
    files.has_output("FilesBucket", Match.object_like({"Value": Match.any_value()}))


def test_no_policy_outside_the_files_stack_changed(lambda_code):
    # The API stack's policies still don't mention s3 (they're the files stack's).
    t = synth(CA_QA, lambda_code)
    assert not any("s3:" in json.dumps(s["Action"]) for s in policy_statements(t["api"]))
