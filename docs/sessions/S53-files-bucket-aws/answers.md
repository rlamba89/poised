# S53: answers (Rahul, 18 Nov 2026, asked at the start of `/build-session S53`)

The brief had nothing to ask; these came up while reading S50's notes (pending.md).

1. **A lifecycle rule on `uploads/` only: yes.** An upload never recorded (the tab closed) is deleted after 1 day. Recorded files are never touched by it: their retention stays C10's (the brief's "no lifecycle rule yet").
2. **S3's move gap (S50 verification 3): fix it in S53.** `moved` is set before `Move`, and the move and its cleanup run with `context.WithoutCancel`, so a copy made just before the caller left is still cleaned up.
3. **Deploy QA by hand: yes**, `make deploy-qa PROFILE=AdministratorAccess-026090536258`. That brings S50–S52 (not pushed yet) to QA too. **No push to GitHub without asking.**
