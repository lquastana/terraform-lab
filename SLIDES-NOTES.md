# Course slides (Bryan Krausen, 004) + CLI cheat sheet — what's new for you

Source: `tf_004_ALL_SLIDES.pdf` (436 slides) and `terraform-cli-workflow-cheat-sheet.pdf`, both in
`My Drive\04 - Formations\Terraform Associate 004\Course slides\` (**not** in this public repo: the slides are marked "do not distribute").
`p. N` = slide number in the PDF.

This file is **not** a summary of the course. You already practiced most of it in labs 01–16.
It keeps only three things:
1. what the slides teach that you have **never drilled** (⭐ = likely exam material);
2. the **slide mistakes** that could cost you a point;
3. a one-page **command/flag sheet** merged with your TRAPS.

---

## 0. Exam logistics (p. 15–22)

- 60 min, online proctored (Certiverse), English only, $70.50, **no free retake**, valid 2 years, pass/fail shown at once.
- ID must match the registration name. Quiet room, webcam + mic; the software flags eyes leaving the screen.
- The slides say **non-native English speakers can request extra time at registration** (p. 15).
  I could not confirm it on developer.hashicorp.com → **check it on the booking form when you register**. If it's offered, take it.
- 004 vs 003: ~70 % overlap; 4 additions = `depends_on`/`create_before_destroy` · custom conditions · ephemeral & write-only · more HCP Terraform (workspaces, projects, governance).
- The course's own warning (p. 25): people fail by **never booking the exam** and by **memorizing practice exams**. Both apply to you.

---

## 1. Never drilled — by domain

### D2 Fundamentals
- ⭐ Core components listed by the course: **Terraform Core, Providers, Resources, State, Modules** (p. 44).
- Resource **name** rules: starts with a letter or `_`; then letters, digits, `_`, `-` (p. 133).
- Providers: source code lives on GitHub, **docs on the Registry**; downloaded to the machine that runs Terraform (p. 121).
- Put provider credentials in **environment variables**, never in the `provider` block (p. 119).

### D3 Core workflow
- ⭐ `terraform validate` **does not call the providers** → it can't catch every error, and it **needs `init` first** (p. 90–91).
- ⭐ `.terraform/` = `providers/` + `modules/` cache → **never in Git**, safe to delete, `init` rebuilds it (p. 70–71). The **lock file** goes **in** Git (p. 69).
- `init` output itself tells you: rerun init after changing **modules or backend** (p. 69).
- The graph lets Terraform run independent resources **in parallel** (p. 77–79) — default `-parallelism=10` (your Whizlabs miss).
- `apply -input=false` = for CI (no prompts) (p. 83). `destroy -target=ADDRESS` destroys one resource (p. 88).
- `terraform -install-autocomplete` (p. 98). `terraform plan -destroy` = preview a destroy (p. 100).

### D4 Configuration
- ⭐ **`replace_triggered_by`** (lifecycle): replace this resource when another resource/attribute changes (p. 285). Never seen in your labs.
- ⭐ **Order of the 4 validations**: variable `validation` → `precondition` → `postcondition` → `check` (p. 288).
- `check` = **top-level block only**, runs **last** in plan/apply, **warning** (p. 296).
- ⭐ Where ephemeral values are allowed (p. 327): locals, **provider blocks**, ephemeral resources, ephemeral variables, ephemeral outputs, **provisioner blocks**, **write-only arguments**. **Not** in normal resource arguments → "Invalid use of ephemeral value" (p. 328). Ephemeral = Terraform **1.10+** (p. 326).
- `ephemeral "type" "name" {}` is a **new block type** (not `data`, not `resource`), opened/closed during the run (p. 330).
- Secrets end up in **4 places**: state, logs/console, Git, **saved plan files** (p. 303). `sensitive` = "hide from logs", **not** encryption, and the value still reaches the provider (p. 308).
- Env vars (`TF_VAR_x`) keep secrets out of **Git**, **not** out of **state** (p. 313). Reading from a secrets manager (data source) → still in state (p. 316).
- Vault **dynamic credentials**: short TTL, auto-revoked; not written to state when read through an **ephemeral** resource (p. 337–338).

### D6 State
- ⭐ **S3 backend native locking: `use_lockfile = true`. DynamoDB locking is deprecated** (p. 179). Brand-new for you.
- Backend config lives in the `terraform` block, never in a provider block; `init` after any backend change (p. 178).
- Legacy → modern mapping (p. 187): `state mv` → `moved` · `state rm` → `removed` · `terraform import` → `import` block. "Know the commands exist, focus on the blocks."
- `plan -refresh-only` = preview only · `apply -refresh-only` = writes the state (p. 191).
- Workspace states: `terraform.tfstate.d/<name>/terraform.tfstate`; `default` stays at the root (p. 202). Commands: `list / new / select / show / delete` (p. 203).

### D7 Maintain
- ⭐ `TF_LOG_CORE` / `TF_LOG_PROVIDER` take the same levels; `TF_LOG_PATH` **appends**, creates the file, and needs `TF_LOG` (or `_CORE`/`_PROVIDER`) (p. 343–344).
- `removed` workflow: add `removed` + delete the resource block → plan → apply → you may then delete the `removed` block (p. 246–248). Same "clean up afterwards" idea for `moved` (p. 242).

### D8 HCP Terraform — biggest gap
- ⭐ **API token types** (p. 364):
  - **Organization** token → manages teams, membership, workspaces; **cannot run plan/apply**.
  - **Team** token → for CI/CD, can run plan/apply on the team's workspaces.
  - **User** token → same rights as the user; the **only** type that works across **several organizations**.
  - **Audit trail** token → **read-only**, audit API only.
- ⭐ `TF_TOKEN_app_terraform_io=<token>` = `terraform login` without a browser (CI) (p. 365). Token from `login` is stored **in plain text** in `credentials.tfrc.json` (p. 360).
- ⭐ **Local execution mode**: HCP only stores state; **workspace variables and variable sets are NOT used** (p. 373). **Agent** mode = self-hosted agents for private/on-prem networks (p. 374). Execution mode is set **per workspace**, inherited **org → project → workspace** (p. 375, 381).
- ⭐ **Projects** (p. 380–381): every workspace is in **exactly one** project; the **Default Project** can be renamed, **not deleted**; only **empty** projects can be deleted; `project` in the `cloud` block needs Terraform **1.6+**.
- ⭐ **Variable set scopes**: global / project / workspace (p. 386). Precedence (p. 387–388): workspace variable **beats** variable set · a **priority** variable set beats more specific scopes · in **CLI-driven** runs, `-var` and `TF_VAR_` beat workspace values · two sets at the same scope → **alphabetical order** of set names decides.
- ⭐ **Teams** (p. 392–395): permissions are **additive, highest wins**; the **Owners** team always exists with full admin; team visibility = **visible** or **secret**; project levels = Read / Write / Maintain / Admin / Custom; workspace levels = Read / Plan / Write / Admin / Custom.
- ⭐ **Private registry** (p. 401–406): modules **and providers**; publishing from **VCS with Git tags** (`v1.0.0`); you can also add **curated public** modules; everyone in the org can use it, publishing needs **Manage Private Registry**. Source: `app.terraform.io/<ORG>/<NAME>/<PROVIDER>`.
- ⭐ **Policies** (p. 412–422):
  - evaluated **after plan, before apply**; if the **plan fails, policies never run**; Sentinel also sees **cost estimation** data;
  - **Sentinel** = 3 levels: advisory (warning) · soft-mandatory (stops, overridable) · hard-mandatory (stops, nobody overrides);
  - **OPA** (Rego, CNCF) = **2 levels**: advisory · **mandatory** (stops, overridable with Manage Policy Overrides — checked in the docs);
  - a **policy set = one framework only**; scoped global / projects / workspaces; workspaces can be **excluded**; managed by UI, VCS or API; Sentinel **and** OPA can apply to the same workspace;
  - policies **cannot**: monitor after deployment, remove existing resources, analyze runtime behavior.
- ⭐ **Health assessments** (p. 425–427): about **every 24 h**; **drift detection** (real infra vs state) + **continuous validation** (re-runs `check`, pre/postconditions); "Health warning" status; **Standard and Premium** tiers; enabled per workspace or org-wide. They **detect, never fix**.
- ⭐ **Run triggers** (p. 431): fire on a **successful apply** of a source workspace; up to **20 source workspaces** per workspace.
- **Change requests** = to-do items an admin attaches to workspaces (p. 433–435). **Explorer** = cross-workspace visibility (versions, providers, modules…) (p. 436).
- Tiers (p. 354, "subject to change"): Free (500 managed resources) · Essentials · Standard · Premium.

---

## 2. Slide mistakes — don't learn these

| Slide | What it says | The truth |
|---|---|---|
| p. 170 | `~> 1.11.0` = "1.11.x **or greater**"; `~> 5.87.0` = ">= 5.87.x" | `~> 1.11.0` = `>= 1.11.0, < 1.12.0` (only the **last written** number moves). Your Whizlabs Q60 trap. |
| p. 158 | Precedence: defaults < env < "*.tfvars files" < *.auto.tfvars < CLI | Only `terraform.tfvars` / `terraform.tfvars.json` load automatically; other `.tfvars` need `-var-file`. Full order: default < `TF_VAR_` < `terraform.tfvars` < `terraform.tfvars.json` < `*.auto.tfvars` (alphabetical) < `-var` / `-var-file` (last one wins). |
| p. 156 | "Terraform automatically loads a .tfvars file if it exists" | Same as above: only those two names + `*.auto.tfvars`. |
| p. 405 | `app.terraform.io/<ORG>/terraform/<NAME>/<PROVIDER>` | `app.terraform.io/<ORG>/<NAME>/<PROVIDER>` (p. 406 gives the right one). |
| p. 416 | Hints that hard-mandatory is Sentinel's default | The Sentinel docs say **advisory** is the default. Unlikely to be asked: don't spend time on it. |
| Cheat sheet | Precedence row `ENV < terraform.tfvars < *.auto.tfvars < -var-file < -var` | Misses `terraform.tfvars.json`; `-var` and `-var-file` are the **same level** — the one written **last** on the command line wins. |

---

## Video plan (Udemy course, 27/167 done on 2026-12-18)

Don't watch the whole course (23.5 h): you already did most of it as labs. Watch at **1.5×**, only the following videos, then do the quiz right away.

| Block | Videos | Time at 1.5× | Then |
|---|---|---|---|
| **A — D8 (biggest gap)** | 127 auth & tokens · 128 HCP workspaces · 130 execution modes · 134 projects · 136 variable sets · 138 teams & permissions · 139 private registry · 140–141 Sentinel & OPA · 142 additional features (health, run triggers, change requests, explorer) | ~80 min | **Quiz 12** |
| **B — other gaps** | 21 core components · 36 validate · 66 remote state (`use_lockfile`) · 108 lifecycle (`replace_triggered_by`) · 111 the 4 validations · 119 ephemeral & write-only · 122 debugging | ~50 min | **Quizzes 9, 10, 11** + `DRILL-SLIDES.md` |
| **C — new questions** | no video | — | **Quizzes 3 to 8** (questions you have never seen) |
| **D — final review** | 145–153 objective reviews (one per domain) | ~70 min | the misses of A–C |
| **E — mock** | — | 60 min | **Practice Exam #1**, exam conditions, then book/take the exam |

Skip: 10–15 (install, cloud credentials), all "Lightboard" videos, demos and Udemy labs for topics already done in labs 01–16 (they need AWS/Azure and UB Pro anyway), sections 42–106 except the quizzes.

## 3. One page: commands, flags, env vars (cheat sheet + your traps)

| You want to… | Command / flag | Your trap |
|---|---|---|
| set up a folder (providers, modules, backend) | `init` (creates/updates `.terraform.lock.hcl`) | lock file = **providers only**, created by `init`, not `apply` |
| upgrade providers within constraints | `init -upgrade` | `apply` never upgrades |
| move state to a new backend / ignore old | `init -migrate-state` / `init -reconfigure` | |
| format / check format in CI | `fmt` / `fmt -check -recursive` | `fmt` = current dir only without `-recursive` |
| check syntax | `validate` (after `init`, no provider calls) | |
| save a plan, apply it with no prompt | `plan -out=f` → `apply f` | stale plan if state changed |
| accept drift, infra untouched | `plan/apply -refresh-only` | `refresh` is deprecated |
| force one replacement | `apply -replace=ADDR` | `taint` is deprecated |
| no prompts in CI | `-auto-approve`, `-input=false` | |
| one resource only | `-target=ADDR` (exceptional use) | |
| list / show one / raw JSON | `state list` / `state show ADDR` / `state pull` | `show` = whole state or a plan file |
| unlock a stuck lock | `force-unlock LOCK_ID` | no `init -unlock` |
| import + generate code | `import {}` + `plan -generate-config-out=f` | legacy `import ADDR ID`: resource block first |
| change provider source in state | `state replace-provider` | |
| provider schemas | `providers schema -json` | |
| test expressions | `console` | `element` **wraps** |
| dependency graph | `graph` | |
| HCP auth | `login` / `TF_TOKEN_app_terraform_io` | `login` **before** `init` with a `cloud` block |
| logs | `TF_LOG=TRACE…`, `TF_LOG_CORE`, `TF_LOG_PROVIDER`, `TF_LOG_PATH` | `TF_LOG_PATH` alone = no log |
| input variable | `TF_VAR_name` | lowest priority after the default |
| other | `TF_DATA_DIR` (moves `.terraform/`), `-parallelism=10` (default) | Whizlabs misses |
