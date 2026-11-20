# S54: answers (Rahul, 19 Nov 2026, asked at the start of `/build-session S54`)

1. **Who builds templates: (b), hospital admins too.** A whole-trust admin builds the trust's templates, each for every hospital or for one hospital. An admin of one hospital also builds templates for their own hospital. Any clinician at a hospital uses them. *Not the brief's recommendation*, which was whole-trust admins only.
2. **The platform's templates: (b), three ready-made:** "Full POA", "Anaesthetist summary" and "GP letter". Platform admins edit them in the admin console. *Not the brief's recommendation* (one). What the last two hold is the builder's guess until a clinician checks them.
3. **A Question Set block's answers: (a), an option on the block:** the validated answers (the default), the patient's, or both. A set not validated yet shows the patient's, marked as not validated.
4. **Where a document opens: (a), a "Documents" menu on the episode page and the POA Summary,** listing the hospital's templates. The document opens at its own address (`…/episodes/{eid}/documents/{tid}`).

Also asked: the C9 planning docs (the S54–S59 briefs and the split's doc edits) were committed first, locally, with Rahul's yes (`cdbcbaa`), so S54's diff holds only S54's work.
