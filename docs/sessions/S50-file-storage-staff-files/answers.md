# S50 answers

Asked by the conductor (`/run-sessions S50 S52`), 15 Nov 2026.

1. **Local storage (the plan said MinIO).** Answer: **(a) Go's own local store** (`STORAGE=local`), but **only for building and testing locally**. Rahul's note: "otherwise in prod when hosted it should live in aws s3; for local: go local store is fine". Hosted environments (QA and later production) use AWS S3, brought in S53.
2. **Removing a file.** Answer: **(a) Staff mark it Removed, with a reason.** The file stays in storage. Staff still see it struck through, with who, when and why. The patient no longer sees it. It's deleted when the trust's retention period ends (C10).
3. **Checking the type (FIL-03).** Answer: **(a) Two checks.** Before signing, the extension and the declared type are on the list, and the policy pins the type and 25 MB. After the upload, Go reads the first bytes and checks the signature (PDF, JPEG, PNG, HEIC, DOC, DOCX). A mismatch is removed from storage and refused (400).
4. **Changing who can see a file.** Answer: **(a) Staff can share a hospital-only file later, or stop sharing one.** Sharing sends the message (S51), and each change adds an automatic General notes line.
