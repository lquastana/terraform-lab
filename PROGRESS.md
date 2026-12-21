# Terraform Associate (004) — Progress

- **Target:** HashiCorp Certified: Terraform Associate **(004)** — exam week of **2026-12-15** (delivered by Certiverse).
- **Note:** 003 was retired on 2026-01-07. The 004 exam tests **Terraform 1.12**; this lab runs **1.16.6**.
- **Cadence:** Tue & Wed 06:45–07:45 · Sun 10:00–12:00 · occasional 2 h block on a day off. One `.tf` file (or module) committed per session.
- **Status legend:** ⬜ To do · 🟨 Seen · ✅ Mastered · a ticked sub-objective = practiced hands-on at least once

## Session log

| # | Date | Duration | Covered | Folder |
|---|------|----------|---------|--------|
| 1 | 2026-10-20 | 60 min | Installed Terraform 1.16.6 (HashiCorp APT repo) + VS Code extension in WSL; read the 004 objectives; first project: `local_file` with the `local` provider (v2.9.1), full cycle fmt → init → validate → plan → apply → state list/show → destroy; read the state file line by line | `01-local-file/` |
| 2 | 2026-10-20 | 40 min (bonus, evening) | Two providers (`local` 2.9.1 + `random` 3.9.1); `random_pet` → `local_file` implicit dependency; variable `greeting` + 2 outputs; idempotency ("No changes"); `-var` triggers `-/+` replacement (`# forces replacement`); variable precedence experiment (tfvars / `TF_VAR_` / `-var`) | `02-random-local/` |
| 3 | 2026-10-20 | 30 min (bonus, evening) | State refactoring: `moved` block (rename `local_file.hello` → `greeting` with 0 to add/destroy); drift (file edited by hand → `local_file` seen as deleted → `+ create`); `removed` block with `destroy = false` (object kept on disk, dropped from state, "Removed resource still exists" error when the resource block is still there) | `03-state-refactor/` |
| 4 | 2026-10-21 | 60 min | `map(object)` variable; `for_each` (addresses `local_file.service["fhir"]`); `for` expression with `if` filter in `locals`; data source `local_file` reading a hand-made file; functions `join`, `trimspace`, `length`; `count` vs `for_each` experiment (removing a middle item shifts `count` indexes); `$( )` is bash, HCL interpolation is `${ }` | `04-collections/` |
| 5 | 2026-10-23 | 2 h (day off) | New in 004: `depends_on` (hidden dependency), `create_before_destroy` (`-/+` → `+/-`, "deposed object"), `prevent_destroy` (blocks the whole run), `ignore_changes`; variable `validation`, `precondition`, `postcondition` with `self`, `check` block (warning only); `sensitive` variable/output (hidden in CLI, plain text in state and with `output -raw`); ephemeral `random_password` (opened/closed each run, never in state, rejected in `content`: not a write-only attribute) | `05-lifecycle/` |
| 6 | 2026-10-23 | 25 min (day off, after session 5) | First child module `modules/service-file` (variables / main / outputs, heredoc content, `path.root`), called twice from the root; module addresses `module.fhir.local_file.this`; traps: parent can't read child resources (only outputs), `version` only for registry modules | `06-modules/` |
| 7 | 2026-10-25 | 40 min | Module pulled from GitHub (`git::…//06-modules/modules/service-file?ref=service-file-v1.0.0`), tags `v1.0.0` / `v1.1.0`, `for_each` on a module (`module.service["fhir"]…`), downloaded once per module block, "Module source has changed" → `init`; import block + `plan -generate-config-out` (random_string), old `terraform import` (needs the resource block first); state CLI (`state list/show`, `show`, `output -json`, `state pull`, `providers`); `TF_LOG` DEBUG (208 lines) vs TRACE (2,373), `TF_LOG_PATH` alone = no log, `TF_LOG_PROVIDER` | `07-modules-advanced/` |
| 8 | 2026-10-28 | 35 min (+ drill 2) | `backend "local" { path }` + `init -migrate-state` (state copied, "No changes" after); "Variables not allowed" in backend → partial configuration `-backend-config="path=…"`; state locking live with 2 terminals (`.partial.tfstate.lock.info`, "Error acquiring the state lock", `-lock-timeout`); CLI workspaces (`terraform.tfstate.d/dev/`, `default` can't be deleted, non-empty workspace can't be deleted) | `08-backends/` |
| 9 | 2026-10-29 | 1 h (bonus, afternoon) | HCP Terraform: free account + organization `lquastana-lab`; `terraform login` (token in `~/.terraform.d/credentials.tfrc.json`); `cloud` block → workspace `terraform-lab` created by `init` (CLI-driven workflow); remote run streamed to the terminal; `local_file` written on the ephemeral worker, not locally (Remote execution mode); state stored in HCP; workspace Terraform variable `greeting = Bonjour` overrides the default | `09-hcp/` |
| 10 | 2026-10-31 | 1 h (bonus, Saturday) | VCS-driven workflow: project `terraform-lab`, variable set `lab-common` (`env = lab`) scoped to the project, workspace `terraform-lab` connected to GitHub (working directory `10-vcs`, trigger only on that path — proven when a change to `09-hcp/` started no run), no `cloud` block needed; PR #2 → speculative plan as a GitHub check, merge to `main` → automatic run; CLI `apply` refused on a VCS workspace | `10-vcs/` |
| 11 | 2026-11-07 | 1 h (Saturday, local only) | CLI lab on the mock-exam misses: `fmt -check -recursive` (exit 3 → 0), `plan -out` → `show tfplan` → `apply tfplan` (no prompt) → second apply = "Saved plan is stale"; `output -json` vs `-raw`; `apply -replace` ("as requested", `-/+`); `state mv` without renaming the code = destroy + create; `state rm` = object forgotten (orphan) → remove the block too; `console` (`cidrsubnet`), `providers` | `11-cli/` |
| 12 | 2026-11-10 | 1 h (Tuesday evening) | Syntax lab on the mock exam 2 misses: "Reference to undeclared resource" without `data.`; console: `merge` (last map wins), `concat`, `join` / `split`, `flatten`, `lookup`, `toset` (dedup); `dynamic "source"` in `data.archive_file` (3 generated blocks, iterator = block name); `postcondition` with `self`; sensitive variable → root output must be `sensitive = true`; `count` + `for_each` → "Invalid combination" | `12-syntax/` |
| 13 | 2026-11-11 | 40 min (holiday morning) | Drill 6 (8/15) + explanations + re-drill (6/7) on HCP vocabulary and domain 7; live proof of what a state contains (top-level keys, `grep` → no `variable`, sensitive output value in plain text); `*.zip` added to `.gitignore` | — |
| 14 | 2026-11-15 | 2 h (Sunday evening, after the A Viculese race) | Mock exam 3 (37/50) + **state lab**: inspected `terraform.tfstate` (address → id = mapping, `dependencies` = metadata); `-replace` on the pet also replaced the dependent file; `serial` 3 → 8 (one increment per state write), `lineage` unchanged; `plan -refresh=false` misses a hand-edited file, `plan` sees it (state as cache); block deleted from code → "will be destroyed (because … is not in configuration)" = the state remembers what the code forgot; a drifted `local_file` is treated as deleted at refresh | `13-state/` |
| 15 | 2026-11-16 | (cloud session, morning) | `FLASHCARDS.md`: 18 cards built only from repeat offenders | — |
| 16 | 2026-11-16 | 45 min (Monday evening) | Spoken flashcard round (1st pass 4.5/9, immediate 2nd pass on the misses 5/6, card 05 precedence complete from memory); bilingual HTML page `flashcards.html` (FR/EN, quiz/read modes, code examples, card 19 added); state drill 7/10 | `flashcards.html` |
| 17 | 2026-11-19 | 50 min (Thursday evening, interrupted by a call) | Flashcard warm-up 4.5/5 + mini mock 20 Q: **16/20 (80 %)** | — |
| 18 | 2026-11-21 | 45 min (Saturday evening) | Mock exam 4: **44/50 (88 %)**, HCP domain perfect | — |
| 21 | 2026-11-28 | 19:21–20:55 (Saturday evening; HCP at-a-glance table read, D8 drill left for next time) | Mock exam 5 (45/50, 90 %) + D7 inspection matrix on one state (`state list` / `state show` / `show` / `state pull` / `output` / `providers`: 6/6) + D7 drill 5/6 (`TF_LOG_PATH` alone: an empty file can appear, but **no log is written** without `TF_LOG` — checked live) | — |
| 22 | 2026-12-04 | 09:45–10:45 (Friday morning, RTT; Wednesday's slot lost to a broken phone; extended to 10:45 at his request) | **TP 16-relay, step 1/3 (CLI-driven)**: HCP project `relay`, variable set `relay-common` scoped to the project (`app = relay`, `env = lab`), `cloud` block with `project` + `tags`, `terraform init` created workspace `relay-dev`, workspace variable `env = dev` → output shows `env = dev` (**workspace variable beats variable set**, checked live). Fixed: `data "terraform_data"` → `resource` (managed only), arguments go in `input`, read `terraform_data.deploy.output`. Next: step 2 `relay-staging` VCS-driven (PR = speculative plan), step 3 `relay-prod` API-driven from GitHub Actions on tag `v*`. Before that, **D8 drill** (HCP Terraform, 10 Q): 8/10. Right: VCS apply refused, PR = speculative plan, projects group workspaces, soft-mandatory = overridable, policies between plan and apply, run **trigger** (3rd time asked, first time right), variable sets, Local execution mode. Missed: Q1 CLI-driven workflow (answered VCS-driven) · Q10 `cloud { workspaces { … } }` accepts `name` **or** `tags` (+ `project`), not `path` (`prefix` = old `remote` backend). No justifications given | `16-relay/` |
| 23 | 2026-12-05 | 20:21–21:26 (Saturday evening, after a 2 h nap; replaces the 14:00–16:00 slot) | **Whizlabs Practice Test 1** (logged as "PT2" at the time; Whizlabs lists it as Practice Test 1; third-party questions, exam mode): **42/60 (70 %)** in 46 min. Correction in chat; end-of-session quiz skipped (he had just read every explanation). Pattern: **7 True/False misses, all answered False** (workspaces = several states for one config, init after a new provider, plan prompts for a missing variable, destroy also empties the state, dynamic blocks, Consul locking, `state rm`). New: `terraform state replace-provider`; legacy `terraform import ADDRESS ID` (address first); `~> 3.10.0` = 3.10.x only; Terraform core runs the providers (plugins). 4 Whizlabs questions disputed (Q24, Q26, Q33, Q59) | — |
| 24 | 2026-12-06 | 20:13–21:00 (Sunday evening) | **Whizlabs video course, section "Terraform Cloud and Enterprise capabilities"** (videos 61 Terraform Cloud, 62 Enterprise Features, 63 Sentinel + section quiz 66) to cover 8b, the only sub-objective never practiced. Mix-up first: "Resume" on the dashboard replayed video 8 (providers) instead. Then **True/False drill on HCP governance: 10.5/12 (88 %)** — the "always False" reflex of the 2026-12-05 test did not show (7 correct T). Final 5-question quiz skipped at his request | — |
| 25 | 2026-12-13 | 10:01–11:10 (Sunday morning; stopped early to join a friend at the Pietrosella cross) | Warm-up 6/8, then **Whizlabs Practice Test 2** (exam mode): **47/60 (78 %)** in 39:45, corrected in chat. True/False 17/20, the 3 misses again "False" on a true statement. Lab `17-init` (`init` creates the lock file, `count` scaling, `providers schema -json`) prepared but **not done**; final quiz skipped (he had to leave). Tutor's mock exam 6 (50 Q) written but not taken. **Next: review the 13 misses** | — |
| 20 | 2026-11-25 | 20:42–20:56 (Wednesday evening) | Warm-up 2/4 (lock file confused with the state: "everything starting with `.terraform` is about providers, the tfstate is about resources"); **alias lab**: two `random` provider configurations → **1** block in the lock file (one provider = one version), state records `provider[".../random"]` vs `provider[".../random"].second` per resource; quiz 4/5 | `15-providers/` |
| 19 | 2026-11-24 | 25 min (Tuesday evening, 20:43–21:07) | Warm-up on mock 4 misses (2.5/6) + proof on a real `.terraform.lock.hcl` (only `provider` blocks, 0 module/resource lines); **functions lesson in the console**: `lookup`, `merge`, `zipmap`, `keys`, `element` (wraps) vs `[i]` ("Invalid index"), `contains`, `distinct`/`toset`, `format`, `replace`, `length`, `coalesce`, `try`, `can`, `cidrsubnet`, `cidrhost`, `jsonencode`/`jsondecode`, `base64encode`, `file` (raw) vs `templatefile` (rendered); reference of every variable type with an example. Quiz 4/5 | `14-functions/` |

## Quiz log

| Session | Date | Score | Missed |
|---------|------|-------|--------|
| Bike quiz 1 | 2026-12-19 | **56/70 (80 %)** | Vélo app, 11:45–12:48 on the home trainer, 201-question bank, answers by voice. 13 notions missed, **6 of them D8**: Agent execution mode (twice in the ride; also mock 5) · default execution mode = Remote · run task ≠ run trigger (3rd miss) · projects group workspaces (drill 6) · policy checks after the plan, before the apply · private registry source `app.terraform.io/ORG/NAME/PROVIDER` (mocks 3 & 4). D7: old `terraform import` needs the resource block first (mock 4) · after an import, `plan` = No changes is the proof · `output -raw name`. D6: `init -reconfigure` to an empty backend → plan recreates everything. D4: data source on Vault → secret in the state in clear text (quiz 1 topic) · `merge` (mock 2) · variable with no type and no default = required, `any`. Only the misses were recorded that day; from 2026-12-21 the app logs every answer (`quiz-log.txt`) |
| Bike quiz 2 | 2026-12-21 | **87/102 (85 %)** | Vélo app, 16:08–17:10, 246-question bank, 88 distinct questions (74 right at the first try). The 45 new wordings of the 2026-12-19 misses: **39/45 at the first try**. Per domain (first try): D2 3/4 · D3 5/7 · D4 19/21 · D5 8/8 · D6 6/7 · D7 12/16 · D8 21/25. Fell again (already missed on 12-19): `terraform import` command writes **the state only** (wrong twice in the ride: answered "the state and the code") · Agent mode: the state stays in HCP, and **the agent calls out** (no inbound port) · `init -reconfigure` does not delete the old state, it ignores it · `output -raw` = string, number, bool only · `concat` (lists) vs `join` (list → string) vs `merge` (maps). New misses: Local execution mode (HCP = state only: no workspace variables, no policy checks) · `terraform login` **before** `init` with a cloud block · `terraform state pull` (raw JSON; `state list -json` does not exist) · `TF_LOG_PATH` alone = no logs · typing `terraform apply` = CLI-driven, not API-driven · `terraform show tfplan` · the state does not store input variables · an ephemeral value in a normal argument = error (confused with sensitive). Every repeated miss was right at the second ask, except the import one (third ask) |
| Warm-up 25 | 2026-12-13 | 6/8 | Q5 `element(["a","b","c"], 4)` = `"b"` (answered `null`; 4th miss on wrapping) · Q6 `terraform apply` typed in a terminal + remote run = **CLI-driven** (answered API-driven; 3rd miss). Right: lock file, prompt for a missing variable (T), workspaces = several states (T), `rule.value`, `~> 3.10.0`, policy set scope (F). No justifications |
| 1 | 2026-10-20 | 4/5 | Q4 sensitive values are stored in plain text in state |
| 2 | 2026-10-20 | 4/5 | Q4 `output` (not `variable`) exposes values and passes them from child to parent module |
| 3 | 2026-10-20 | 4/5 | Q4 accept drift into state without changing infra = `terraform apply -refresh-only` (`terraform refresh` is deprecated) |
| 20 | 2026-11-25 | 4/5 | Lock file, alias count, provider field in state: all right. Q4 `element(["a","b","c"], 5)` = `"c"` (5 mod 3 = 2) — 3rd miss on `element` wrapping: **like a clock face, after the last you start again at the first** |
| 19 | 2026-11-24 | 4/5 | Q1 `element(["x","y"], 3)` = `"y"`: `element` **wraps** (3 mod 2 = 1), never `null`, never an error |
| Mini mock | 2026-11-19 | **16/20 (80 %)** | First time at the target. Warm-up 4.5/5 (`setting.` prefix finally right, but wrote `.variable` instead of `.value`). Q9 `{for n in var.names : n => length(n)}` → braces + `=>` build a map (square brackets = list) · Q10 locals: C **and** E (computed in the module + avoid repetition) · Q17 raw state JSON = `terraform state pull` (`state show` = one resource) · Q20 several HCP workspaces = `workspaces { tags = [...] }` |
| Drill 8 (state) | 2026-11-16 | 7/10 | S1 block deleted from code → plan **destroys** it (tonight's "No changes" came from a drifted file) · S7 state lost → plan wants to **recreate everything**, never re-imports by itself · S10 `state show` = all attributes of one resource (`state list` = addresses only). Added as card 19 |
| Drill 7 | 2026-11-13 | 6/8 | Warm-up before mock 3, options reshuffled: state contents, import, alias, soft-mandatory, `data.`, sensitive output all right. Q4 `dynamic "setting"` → `setting.value` (2nd miss) · Q5 queue a run in another workspace = **run trigger** (2nd miss). No justifications given |
| Drill D8 | 2026-12-04 | 8/10 | Q1 terminal + remote run = **CLI-driven** (not VCS-driven) · Q10 `workspaces` in the `cloud` block = `name` or `tags`, not `path` / `prefix`. Run trigger right for the first time. No justifications |
| Drill T/F 8b | 2026-12-06 | 10.5/12 | Q2 soft-mandatory override = only users with the **manage policy overrides** permission (e.g. owners), not anyone who can queue a run · Q5 a policy set is **global OR scoped** to projects/workspaces (answered "whole organization" only). Right: policies between plan and apply, hard = nobody overrides, run task ≠ run trigger (justified), teams = people / projects = workspaces, private registry = modules + providers, health assessments detect but never apply. Justifications given this time |
| Drill 6b | 2026-11-11 | 6/7 | Re-drill after the explanations: run tasks, policies, projects, Local mode, import, alias all right. Q6 state contents: picked "the `variable` blocks" again (3rd time) → proved with a real `terraform.tfstate`: no `variables` key, only `outputs` + `resources` + metadata |
| Drill 6 | 2026-11-11 | 8/15 | Q5 policies after plan · Q6 run **tasks** ≠ run triggers · Q7 **projects** group workspaces (teams = people) · Q8 **Local** execution mode · Q9 import `to`/`id` · Q14 state purposes · Q15 `provider = azurerm.west`. Q9 and Q14 = mock exam 2 questions reshuffled, answered with **the old letters** → answer with letter + justification from now on |
| 12 | 2026-11-10 | 4/5 | Q3 inside `dynamic "ingress"`, the iterator is **`ingress`** (`ingress.value`), not `each` — even right after the warning |
| 11 | 2026-11-07 | 5/5 | — (stale plan, `output -raw`, `state mv` without code rename, `state rm` orphan, `cidrsubnet`) |
| Drill 5 | 2026-11-07 | 9/10 | CLI commands drill: all 5 mock-exam misses fixed. Q10 stuck lock = `terraform force-unlock LOCK_ID` (`init -unlock` doesn't exist) |
| 10 | 2026-10-31 | 5/5 | — (VCS apply refused, speculative plan, policies between plan and apply, variable sets, workspace beats variable set) |
| Drill 4 | 2026-10-31 | 7/8 | Q8 the lock file records provider versions + checksums, **not** module versions. All the other traps right (count, for_each, precedence, migrate-state, TF_LOG, refresh-only) — after the TRAPS episodes |
| 9 | 2026-10-29 | 5/5 | — (terraform login, remote worker, `cloud` block, Local execution mode, sensitive = write-only) |
| Drill 3 | 2026-10-29 | 3/6 | Q1 `for_each`: removing `"a"` destroys only `["a"]` · Q3 `-var` always wins · Q6 `-reconfigure` doesn't copy the state (`-migrate-state` does). Answers flip from one day to the next → write a traps sheet |
| 8 | 2026-10-28 | 5/5 | — (locking, force-unlock, partial backend config, `-migrate-state` vs `-reconfigure`, workspace state path) |
| Drill 2 | 2026-10-28 | 8/10 | Q1 `count`: removing the **last** item → only `[2]` destroyed (4th miss on `count`) · Q2 precedence: `*.auto.tfvars` beats `terraform.tfvars` beats `TF_VAR_` (2nd miss) |
| Drill 1 | 2026-10-25 | 7/10 | Mixed exam drill, domains 1–7. Q3 `count`: removing the **first** item → `[0]`, `[1]` replaced + `[2]` destroyed · Q6 precedence env < tfvars < auto.tfvars < `-var` · Q7 `version` only for registry sources (public + private), never Git/HTTP/local |
| 7 | 2026-10-25 | 5/5 | — (asked for a detailed explanation of import blocks vs `terraform import`) |
| 6b | 2026-10-23 | 5/5 | — (re-quiz on modules right after the explanations; incl. private registry `app.terraform.io/acme/app/azurerm` accepts `version`) |
| 6 | 2026-10-23 | 1/5 | Q2 registry source = `<NAMESPACE>/<NAME>/<PROVIDER>` · Q3 parent reads `module.<call>.<output>` only · Q4 Git module pinned with `?ref=<tag>`, not `version` · Q5 child variable without default not set → error (end of a 2 h block: fatigue) |
| 5 | 2026-10-23 | 4/5 | Q3 a failing `check` assertion = warning, apply continues (and Terraform never rolls back) |
| 4 | 2026-10-21 | 3/5 | Q2 unordered unique values = `set` (not `map`) · Q3 `count`: removing a middle item → `[1]` replaced + `[2]` destroyed, `[0]` untouched (not "all recreated") |

## Mock exams

| # | Date | Questions / time | Score | By domain | Missed |
|---|------|------------------|-------|-----------|--------|
| W2 | 2026-12-13 | Whizlabs Practice Test 2, 60 Q / 60 min (finished in **39:45**) | **47/60 (78 %)** | Whizlabs domains: workflow 12/14 · configuration 4/8 · maintain 2/3 · basics 10/13 · Cloud 6/8 · modules 2/2 · state 8/9 · other 1/1 · fundamentals 2/2 | Q4 `terraform providers schema` · Q12 `TF_DATA_DIR` · Q14 policy as code = sandboxing + automation · Q16 CLI configuration file is per user (T) · Q25 Terraform Enterprise runs on Linux (Ubuntu, CentOS) · Q26 `-parallelism` default = 10 · Q33 real name = the `name` argument (`testrg`), not the address · Q34 `terraform login` first, no `init` before · Q35 `init` creates `.terraform.lock.hcl` (not `apply`) · Q44 `remote-exec` (no "ssh-provisioner") · Q49 `init` downloads community providers too (T) · Q54 `count` scales (T) · Q59 between two remote states = `state rm` + `import` (not `state mv`). Whizlabs wrong on Q30 (`~> 0.11` = `>= 0.11, < 1.0`), Q22 (no `?version=` in `source`), Q24-D (no `init` after every change), Q10 (flag order is irrelevant) |
| W1 | 2026-12-05 | Whizlabs Practice Test 1 (logged as PT2 at the time), 60 Q / 60 min (finished in **46 min**) | **42/60 (70 %)**, ~42/56 (75 %) without the 4 disputed questions | Whizlabs uses old 003 domain names, not comparable | Q3 read every option (C had no `dynamodb_table`; note: `-migrate-state` IS valid, Whizlabs is wrong) · Q20 `manta` backend removed in 1.3 · Q21/Q23 plugin architecture = core + providers, core calls the providers · Q22 workspaces = several states, one config · Q30 new provider → `init` · Q40 `import ADDRESS ID` order · Q42 missing variable → interactive prompt · Q44 `state replace-provider` · Q47 destroy empties the state · Q48 IAM role over keys · Q50/Q51 dynamic, Consul locking · Q60 `~> 3.10.0` = >= 3.10.0, < 3.11.0 (Whizlabs explanation wrong) |
| 5 | 2026-11-28 | 50 Q / 60 min (finished in **30 min**) | **45/50 (90 %)** | D1 4/4 · D2 5/6 · D3 6/6 · D4 10/11 · D5 5/5 · D6 **7/7** · D7 2/4 · D8 6/7 | Q10 provider configuration used by a resource = in the **state** (not the lock file) · Q26 two letters on a single-answer question (= wrong) · Q40 `plan -generate-config-out` (`import -gen` doesn't exist) · Q42 raw state JSON = `state pull` · Q49 runs on your own infrastructure = **Agent** mode. `element`, `dynamic`, lock file all right |
| 4 | 2026-11-21 | 50 Q / 60 min (finished in **24 min**) | **44/50 (88 %)** | D1 4/4 · D2 4/6 · D3 6/6 · D4 10/11 · D5 4/5 · D6 6/7 · D7 3/4 · D8 **7/7** | Q7 lock file ≠ module versions (card 02, again) · Q10 default provider = the one **without** alias · Q21 default value for a missing key = `lookup` · Q28 public registry = `NAMESPACE/NAME/PROVIDER` · Q36 rename "visible in the plan" = `moved` block (not `state mv`) · Q41 old `terraform import` needs the resource block first. First full mock above the 80 % target |
| 3 | 2026-11-15 | 50 Q / 60 min (finished in **35 min**, on paper) | **37/50 (74 %)** | D1 3/4 · D2 4/6 · D3 5/6 · D4 8/11 · D5 3/5 · D6 6/7 · D7 3/4 · D8 5/7 | Repeat offenders: Q18 `dynamic "rule"` → `rule.value` (4th miss, answered `self`) · Q6 lock file = provider versions + checksums · Q28 private registry = host in front · Q29 `version` → registry only · Q45 VCS workspace + CLI apply = error. New: Q4 idempotency · Q8 default provider = no alias · Q14 apply never upgrades providers · Q21 `length` (no `size`) · Q25 ephemeral → provider block + write-only · Q39 `-reconfigure` → empty backend = recreate all · Q43 `TF_LOG` alone → stderr · Q48 rights on many workspaces = project. Plateau ~73 % → flashcards for the repeat offenders |
| 2 | 2026-11-08 | 50 Q / 60 min (finished in **29 min**) | **36/50 (72 %)** | D1 4/4 · D2 3/6 · D3 7/7 · D4 6/11 · D5 5/5 · D6 6/6 · D7 1/4 · D8 4/7 | Q5 Official = HashiCorp · Q9 state purposes · Q10 `provider = aws.west` · Q18 `data.` prefix · Q21 `merge` · Q24 sensitive root output = error · Q26 `self` · Q28 `count` + `for_each` forbidden · Q40 import `to`/`id` · Q42 `terraform show` · Q43 `crash.log` · Q44 CLI-driven · Q46 soft-mandatory · Q50 speculative plans. Used half the time → rushing |
| 1 | 2026-11-01 | 30 Q / 30 min (finished in ~19 min) | **25/30 (83 %)** | D1 3/3 · D2 4/4 · D3 2/4 · D4 6/7 · D5 3/3 · D6 4/4 · D7 1/3 · D8 2/2 | Q9 `plan -out` · Q10 `fmt -check` · Q12 `data` block · Q26 `plan -generate-config-out` · Q28 `state list` — all "which command / block does X" questions, all practiced in labs |

## Exam objectives — status

| # | Domain | Status |
|---|--------|--------|
| 1 | Infrastructure as Code (IaC) with Terraform | 🟨 Seen (concepts known from Ansible/DevOps) |
| 2 | Terraform fundamentals | 🟨 Seen (session 1) |
| 3 | Core Terraform workflow | 🟨 Seen (session 1) |
| 4 | Terraform configuration | 🟨 Seen (sessions 2, 4, 5: all of 4a–4h practiced) |
| 5 | Terraform modules | 🟨 Seen (sessions 6–7: local + Git `?ref` + `for_each`; quizzes 1/5 → 5/5 → 5/5) |
| 6 | Terraform state management | 🟨 Seen (sessions 3 & 8: 6a–6d all practiced; quiz 8 5/5) |
| 7 | Maintain infrastructure with Terraform | 🟨 Seen (session 7: 7a–7c) |
| 8 | HCP Terraform | 🟨 Seen (sessions 9–10: 8a, 8c, 8d practiced; 8b policies / teams / run triggers in theory only; session 24: Whizlabs videos + T/F drill 10.5/12) |

## To review

- **2026-12-21 — bike quiz of 2026-12-19 (56/70):** the misses are no longer syntax traps (count, lock file, dynamic, element all right) but **HCP vocabulary by pairs**: workflow (who starts the run: CLI / VCS / API-driven) vs execution mode (where it runs: Remote / Local / Agent) · run task (external tool) vs run trigger (workspace → workspace) · project (workspaces) vs team (people) · public `NAMESPACE/NAME/PROVIDER` vs private `HOST/ORG/NAME/PROVIDER`; and **what an import does** (state only; resource block first with the CLI command; `plan` = No changes as proof). 45 new wordings of these 13 notions added to the bike quiz (`velo-tv/tools/quiz_bank/r1.py`), asked first. Next: one hour of bike quiz, then read `quiz-log.txt`.
- **2026-12-21 — bike quiz 2 (87/102):** D5 and D4 are solid; the weak spot is no longer HCP vocabulary in general but **three precise ideas**: (1) *what writes what*: the import command writes the state only, `-reconfigure` copies and deletes nothing, the state stores resources and outputs but not variables, ephemeral = written nowhere; (2) *execution mode = where the run executes, never where the state lives* (always HCP), with Local = HCP as a plain backend and Agent = outbound polling; (3) *the exact command*: `state pull`, `show tfplan`, `output -json` for a list, `TF_LOG` before `TF_LOG_PATH`, `login` before `init`. 43 new wordings added (`velo-tv/tools/quiz_bank/r2.py`), asked first next ride. Speed: median 20 s per answer.
- **2026-12-18 — course slides integrated:** `SLIDES-NOTES.md` (what the Krausen 004 slides teach that was never drilled, slide mistakes, one-page command sheet) + `DRILL-SLIDES.md` (20 Q). Biggest gap = **D8**: token types, Local mode ignores workspace vars, projects, variable set precedence, OPA 2 levels, health assessments, run triggers (20 sources). Also new: S3 `use_lockfile`, `replace_triggered_by`, order of the 4 validations. **Exam still not booked** — check the extra-time option for non-native speakers on the booking form.
- **Next session (2026-12-15): review the 13 misses of Whizlabs Practice Test 2**, exam-relevant first: Q33 name vs address · Q34 login before init · Q35 `init` creates the lock file · Q49 `init` installs any provider · Q54 `count` scales · Q59 `state rm` + `import` · Q26 `-parallelism` = 10 · Q4 `providers schema -json`; then lab `17-init` (prepared, not done). True/False: a simple, correct-sounding statement is usually True (3 misses on 2026-12-13, 7 on 2026-12-05, all answered False).
- **Domain 2 – Terraform fundamentals:** no hands-on experience yet (self-assessment, 2026-10-20).
- **Domain 3 – Core workflow:** same.
- **Domain 6 – State management:** same.
- **Domain 8 – HCP Terraform:** same.
- **New in 004 (not in 003):** 4f `depends_on` / `create_before_destroy`, 4g custom conditions, 4h ephemeral values & write-only arguments, 8c HCP Terraform workspaces & projects. Many prep courses are still 003-based, so check these 4 topics explicitly.
- **Version constraints** (session 1): wrote `>= 2.5` instead of `~> 2.5`. `~>` lets only the rightmost written number move: `~> 2.5` = `>= 2.5, < 3.0`; `~> 2.5.0` = `>= 2.5.0, < 2.6.0`. Right in quiz 1 (Q2); keep checking it in your own code.
- **Provider source address** (session 1): `[HOSTNAME/]NAMESPACE/TYPE`, default hostname `registry.terraform.io` (typo `hasicorp` → init failed).
- **Resource type = provider local name + `_` + type** (session 1): wrote `resource "local"` instead of `resource "local_file"` → caught by `validate`.
- **Saved plans:** `terraform plan -out=tfplan` then `terraform apply tfplan` applies exactly that plan, with no prompt.
- **`terraform fmt`** only formats the current directory; use `-recursive` for subfolders.
- **Import, two ways** (session 7): `import { to = <address>, id = "<real id>" }` → shown in the plan, `plan -generate-config-out=<new file>` writes the resource block (never overwrites a file), several at once, works in CI/HCP · `terraform import <address> <id>` → resource block required first, writes the state immediately, no plan, one at a time, no code generated. After any import: `plan` must say "No changes".
- **`TF_LOG` levels** (session 7, Q3 wrong before the quiz): `TRACE` > `DEBUG` > `INFO` > `WARN` > `ERROR` ("To Debug, Inspect Warnings and Errors"); `JSON` = TRACE in JSON format; `TF_LOG_PATH` alone writes nothing; logs go to stderr; `TF_LOG_CORE` / `TF_LOG_PROVIDER` split them.
- **Modules — all of it** (quiz 6: 1/5): sources = local `./` or `../` (no version) · public registry `<NAMESPACE>/<NAME>/<PROVIDER>` (e.g. `terraform-aws-modules/vpc/aws`) + `version` · private registry `<HOST>/<ORG>/<NAME>/<PROVIDER>` · Git `git::…?ref=<tag>` · the parent sees a module **only through its outputs** (`module.<call>.<output>`) · a child variable without default is **required** → error if the module block doesn't set it (the parent's variables are never inherited).
- **Custom conditions** (missed in quiz 5, Q3, after seeing it live): `validation`, `precondition`, `postcondition` → **error**, the run stops · `check` → **warning**, the run continues. And Terraform **never** rolls back.
- **Sensitive vs ephemeral** (session 5): `sensitive` hides in CLI output only (state, `output -raw`, `output -json` show plain text) · `ephemeral` is never stored (plan or state) and only fits write-only arguments (`*_wo` + `*_wo_version`), provider blocks, other ephemeral values.
- **Types** (missed in quiz 4, Q2): `list` = ordered, index from 0, duplicates OK · `map` = `{ key = value }`, string keys · `set` = unordered, unique values, no index, no keys · `object` = named attributes with their own types · `tuple` = ordered positions with their own types.
- **`count` vs `for_each`** — ⚠️ TRAP #1, missed 4 times (quiz 4 Q3, drills 1 & 2). Picture **numbered seats**: when someone leaves, only the people **behind** them move up. Remove the last → only `[last]` destroyed. Everything **after** the removed position shifts (replaced), the last index is destroyed, everything **before** stays: `count` identifies instances by position → removing a middle item shifts the following indexes (replace + destroy), earlier ones untouched. `for_each` identifies by key → only the removed key is destroyed.
- **Interpolation** (session 4): `${ }` only inside quotes; never `$( )` (bash) and never `${ }` nested inside `${ }`. A bare expression needs no quotes. `validate` doesn't catch it: `$(` is just text.
- **Drift: two paths** (missed in quiz 3, Q4): `terraform apply` = revert reality to the code; `terraform plan/apply -refresh-only` = accept reality into the state, infra untouched. `terraform refresh` is deprecated; `-refresh=false` skips the refresh (the opposite).
- **`init` is not needed before every apply** (session 3): only after adding/changing a provider, a module or the backend.
- **Variables in, outputs out** (missed in quiz 2, Q4): `variable` = input (parameter), `output` = return value (shown after apply, read by a parent as `module.<name>.<output>`), `locals` = internal, `data` = read from outside.
- **Plan display order ≠ execution order** (session 2): the plan lists resources alphabetically; execution follows the dependency graph (`random_pet` was created before `local_file`).
- **`-var` is not remembered** (session 2): each run without `-var` falls back to tfvars / default.
- **Variable precedence** (missed in drill 1, Q6 — "from the most distant to the closest to your command"), lowest → highest: `TF_VAR_` env vars < `terraform.tfvars` < `terraform.tfvars.json` < `*.auto.tfvars` (lexical order) < `-var` / `-var-file` on the CLI (last one wins).
- **State holds secrets in plain text**, even attributes marked sensitive → never commit it, use a remote backend with encryption and access control. **Missed in quiz 1 (Q4).** `sensitive = true` only hides the value in CLI output (plan/apply), not in the state file.

## Sub-objectives checklist

### 1. Infrastructure as Code (IaC) with Terraform
- [ ] 1a Explain what IaC is
- [ ] 1b Describe the advantages of IaC patterns
- [ ] 1c Explain how Terraform manages multi-cloud, hybrid cloud, and service-agnostic workflows

### 2. Terraform fundamentals
- [x] 2a Install and version Terraform providers
- [x] 2b Describe how Terraform uses providers
- [x] 2c Write Terraform configuration using multiple providers
- [x] 2d Explain how Terraform uses and manages state

### 3. Core Terraform workflow
- [x] 3a Describe the Terraform workflow
- [x] 3b Initialize a Terraform working directory
- [x] 3c Validate a Terraform configuration
- [x] 3d Generate and review an execution plan for Terraform
- [x] 3e Apply changes to infrastructure with Terraform
- [x] 3f Destroy Terraform-managed infrastructure
- [x] 3g Apply formatting and style adjustments to a configuration

### 4. Terraform configuration
- [x] 4a Use and differentiate resource and data blocks
- [x] 4b Refer to resource attributes and create cross-resource references
- [x] 4c Use variables and outputs
- [x] 4d Understand and use complex types
- [x] 4e Write dynamic configuration using expressions and functions
- [x] 4f Define resource dependencies in configuration (`depends_on`, `create_before_destroy`) — *new in 004*
- [x] 4g Validate configuration using custom conditions — *new in 004*
- [x] 4h Best practices for sensitive data, incl. secrets management with Vault (ephemeral values, write-only arguments) — *new in 004*

### 5. Terraform modules
- [x] 5a Explain how Terraform sources modules
- [x] 5b Describe variable scope within modules
- [x] 5c Use modules in configuration
- [x] 5d Manage module versions

### 6. Terraform state management
- [x] 6a Describe the local backend
- [x] 6b Describe state locking
- [x] 6c Configure remote state using the backend block (local backend with `path`, partial config, `-migrate-state`; a real remote backend still to see in HCP)
- [x] 6d Manage resource drift and Terraform state (refresh-only, `moved`, `removed`)

### 7. Maintain infrastructure with Terraform
- [x] 7a Import existing infrastructure into your Terraform workspace
- [x] 7b Use the CLI to inspect state
- [x] 7c Describe when and how to use verbose logging

### 8. HCP Terraform
- [x] 8a Use HCP Terraform to create infrastructure
- [ ] 8b Describe HCP Terraform collaboration and governance features — 🟨 seen in theory (session 24, Whizlabs videos 61–63 + drill)
- [x] 8c Describe how to organize and use HCP Terraform workspaces and projects — *new in 004*
- [x] 8d Configure and use HCP Terraform integration

Source: [Exam Content List – Terraform Associate 004](https://developer.hashicorp.com/terraform/tutorials/certification-004/associate-review-004)
