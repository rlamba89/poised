"""FilesStack: the episodes' files bucket (plan C8, session S53; FIL-03, A-14, A-15), one per
country deployment, named in countries.py (A-20). The API never carries a file's bytes: it signs a
presigned POST the browser uploads with (its policy pins the key, the type and 1 byte to 25 MB) and
a 5-minute presigned GET that downloads as an attachment from S3's own address, never ours
(apps/api/internal/storage, S3).

It comes after WebStack (the CORS rule allows the web address only) and grants the functions the
bucket's use here (staff-api and patient-api; the jobs Lambda to list and delete only, S64), so
ApiStack only names it (FILES_BUCKET) and there's no cycle."""

from __future__ import annotations

from collections.abc import Sequence

import aws_cdk as cdk
from aws_cdk import aws_iam as iam
from aws_cdk import aws_s3 as s3
from constructs import Construct

from countries import Environment

# Where an upload form writes (Go's files.StagingKey: uploads/{org}/{episode}/{uuid}); recording a
# file moves it to its final key ({org}/{episode}/{uuid}), which no form can write to.
STAGING_PREFIX = "uploads/"

# Where the API writes a file for someone to download (Go's storage.ExportPrefix): today the audit
# log's export (S64, NFR-07), which holds patients' names and is downloaded with a five-minute link.
EXPORT_PREFIX = "exports/"


class FilesStack(cdk.Stack):
    def __init__(
        self,
        scope: Construct,
        id: str,
        *,
        env: Environment,
        app_url: str,
        roles: Sequence[iam.IRole],
        jobs_role: iam.IRole,
        **kwargs,
    ) -> None:
        super().__init__(scope, id, **kwargs)
        qa = env.stage == "qa"
        self.bucket = s3.Bucket(
            self,
            "Files",
            bucket_name=env.files_bucket,
            block_public_access=s3.BlockPublicAccess.BLOCK_ALL,
            # S3-managed keys; KMS keys are C10's question.
            encryption=s3.BucketEncryption.S3_MANAGED,
            enforce_ssl=True,
            object_ownership=s3.ObjectOwnership.BUCKET_OWNER_ENFORCED,
            # The browser posts the upload form and loads the signed download from the web app's
            # pages, so only that address may read S3's answers (the download's frame needs no
            # CORS, but a GET is allowed for it all the same, as the brief says). CORS doesn't stop
            # another site's form post being stored (no preflight): the signed form (key, type,
            # size, 15 minutes) and POST …/files are what protect the files (S53 test report 1).
            cors=[
                s3.CorsRule(
                    allowed_methods=[s3.HttpMethods.POST, s3.HttpMethods.GET],
                    allowed_origins=[app_url],
                    max_age=3000,
                )
            ],
            # Only uploads never recorded (the tab closed, or a staging copy the move couldn't
            # delete): a day later they're gone. A recorded file is never expired here; retention
            # is C10's (Rahul, 18 Nov, S53 answers 1).
            # The audit log's exports go the same way (S64): the API writes them, the browser has
            # five minutes to download one, and nothing keeps patients' names longer than a day.
            lifecycle_rules=[
                s3.LifecycleRule(id="unrecorded-uploads", prefix=STAGING_PREFIX, expiration=cdk.Duration.days(1)),
                s3.LifecycleRule(id="exports", prefix=EXPORT_PREFIX, expiration=cdk.Duration.days(1)),
            ],
            # A real stage's files are the clinical record: kept even if the stack goes. QA's go
            # with the stack, once emptied by hand (README.md): no auto-delete function, which would
            # be one more thing with the right to delete files.
            removal_policy=cdk.RemovalPolicy.DESTROY if qa else cdk.RemovalPolicy.RETAIN,
        )

        # Put: the presigned POST is signed with the function's role, and the move copies to the
        # final key. Get: Head and the first bytes, the move's source, the signed download.
        # Delete: a refused upload, the move. ListBucket only so a missing object is a 404 (S3
        # answers 403 to a caller who can't list, and Go would take that for an error).
        iam.Policy(
            self,
            "ApiFilesAccess",
            roles=list(roles),
            statements=[
                iam.PolicyStatement(
                    actions=["s3:PutObject", "s3:GetObject", "s3:DeleteObject"],
                    resources=[self.bucket.arn_for_objects("*")],
                ),
                iam.PolicyStatement(actions=["s3:ListBucket"], resources=[self.bucket.bucket_arn]),
            ],
        )

        # The jobs Lambda (S64): retention deletes a deleted episode's files, and housekeeping lists
        # the bucket and deletes what nothing names. It never reads or writes a file.
        iam.Policy(
            self,
            "JobsFilesAccess",
            roles=[jobs_role],
            statements=[
                iam.PolicyStatement(actions=["s3:DeleteObject"], resources=[self.bucket.arn_for_objects("*")]),
                iam.PolicyStatement(actions=["s3:ListBucket"], resources=[self.bucket.bucket_arn]),
            ],
        )

        cdk.CfnOutput(self, "FilesBucket", value=self.bucket.bucket_name)
