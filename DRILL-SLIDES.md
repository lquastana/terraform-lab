# Drill — slide gaps (20 Q)

Built from `SLIDES-NOTES.md`: only notions you have **never** been drilled on, plus 3 old traps (Q3, Q12, Q19).
Rules: **letter + 2–3 words of justification**. Multi-answer questions say so. Answers at the bottom: don't scroll.

**Q1.** A CI pipeline must run `plan` and `apply` in HCP Terraform workspaces. Which token type fits best?
A. Organization token · B. Team token · C. Audit trail token · D. User token of the admin

**Q2.** Which token type can **not** run plans or applies?
A. User token · B. Team token · C. Organization token · D. None of them

**Q3.** True or False: a user token is the only token type that can access several HCP Terraform organizations.

**Q4.** A workspace is switched to **Local** execution mode. Which statement is true?
A. Plans run in HCP, applies run locally · B. State stays in HCP, and workspace variables / variable sets are **not** used · C. State moves back to `terraform.tfstate` · D. Policies still run before apply

**Q5.** Your CI cannot open a browser for `terraform login`. What do you set instead?
A. `TF_VAR_token` · B. `TF_CLOUD_TOKEN` · C. `TF_TOKEN_app_terraform_io` · D. `HCP_TOKEN`

**Q6.** True or False: the Default Project of an HCP Terraform organization can be renamed but not deleted.

**Q7.** Variable set `prod-creds` (project scope) sets `region = eu-west-3`. The workspace itself sets `region = eu-west-1`. No priority flag. Which value is used?
A. `eu-west-3` · B. `eu-west-1` · C. Error: conflict · D. The one created last

**Q8.** OPA policies in HCP Terraform have how many enforcement levels?
A. 1 · B. 2 (advisory, mandatory) · C. 3 (advisory, soft, hard) · D. 4

**Q9.** The plan of a run **fails**. What happens to the policy checks?
A. They run on the partial plan · B. They are never evaluated · C. Only hard-mandatory ones run · D. They run after the fix, automatically

**Q10.** Which **two** things can a health assessment do? (2 answers)
A. Detect drift between real infrastructure and state · B. Re-apply the configuration to fix drift · C. Re-evaluate `check` blocks and pre/postconditions · D. Delete unmanaged resources

**Q11.** A run trigger queues a run in the downstream workspace when…
A. a PR is opened in the source workspace's repo · B. the source workspace finishes a **successful apply** · C. any plan finishes in the source workspace · D. a variable set changes

**Q12.** Correct source for module `vpc` (provider `aws`) in the private registry of org `acme` on HCP Terraform:
A. `acme/vpc/aws` · B. `app.terraform.io/acme/terraform/vpc/aws` · C. `app.terraform.io/acme/vpc/aws` · D. `registry.terraform.io/acme/vpc/aws`

**Q13.** An EC2 instance must be **replaced** every time `aws_security_group.web` changes, even though no argument forces it. Which lifecycle argument?
A. `create_before_destroy` · B. `ignore_changes` · C. `replace_triggered_by` · D. `depends_on`

**Q14.** Put these in the order Terraform evaluates them: `check` · variable `validation` · `postcondition` · `precondition`.

**Q15.** Where can you write a `check` block?
A. Inside a `resource` block · B. Inside `lifecycle` · C. At the top level of a `.tf` file only · D. Inside a `variable` block

**Q16.** An **ephemeral** variable is passed to a normal resource argument (`administrator_login_password = var.db_password`). Result?
A. Works, value hidden in the plan · B. Error "Invalid use of ephemeral value" · C. Works, value stored in state · D. Warning only

**Q17.** S3 backend, Terraform 1.12: what is now the recommended way to lock the state?
A. `dynamodb_table = "locks"` · B. `use_lockfile = true` · C. `lock = true` · D. S3 cannot lock

**Q18.** True or False: `terraform validate` contacts the providers' APIs to check that the AMI ID exists.

**Q19.** `required_version = "~> 1.11.0"`. Which versions can run the configuration?
A. 1.11.0 and anything above · B. 1.11.x only · C. 1.x only · D. exactly 1.11.0

**Q20.** True or False: you can delete the `.terraform` directory; the next `terraform init` recreates it.

---
---
---
---

## Answers

| Q | Answer | Why |
|---|---|---|
| 1 | **B** | Team token = made for automation, can plan/apply on the team's workspaces |
| 2 | **C** | Organization token manages teams/workspaces, never runs plan/apply |
| 3 | **True** | User token = the user's rights, across every org the user belongs to (⚠️ your "False" reflex) |
| 4 | **B** | Local mode: HCP only stores/syncs state; workspace vars & var sets ignored, no remote features |
| 5 | **C** | `TF_TOKEN_` + hostname with `.` → `_` |
| 6 | **True** | Default Project: rename yes, delete no; only empty projects can be deleted |
| 7 | **B** | Workspace variable beats a (non-priority) variable set — you proved it live on 2026-12-04 |
| 8 | **B** | OPA: advisory / mandatory (mandatory = stops, overridable with Manage Policy Overrides) |
| 9 | **B** | No plan → nothing to evaluate |
| 10 | **A, C** | Drift detection + continuous validation; health assessments never change anything |
| 11 | **B** | Successful apply in a source workspace (max 20 sources) |
| 12 | **C** | `<HOST>/<ORG>/<NAME>/<PROVIDER>`; B is the slide p. 405 typo, A is the public format |
| 13 | **C** | `replace_triggered_by = [aws_security_group.web]` |
| 14 | validation → precondition → postcondition → check | inputs first, then before/after each resource, `check` last |
| 15 | **C** | Standalone top-level block; failure = warning |
| 16 | **B** | Resources persist between phases; ephemeral values don't → only write-only arguments accept them |
| 17 | **B** | S3 native lock file; DynamoDB locking deprecated |
| 18 | **False** | `validate` never calls providers (and needs `init` first) |
| 19 | **B** | Only the last written number moves: `>= 1.11.0, < 1.12.0` (slide p. 170 is wrong) |
| 20 | **True** | `.terraform` = cache of providers + modules; not in Git; `init` rebuilds it |

Score: __ /20 · Date: ____ · Misses go to PROGRESS.md › To review.
