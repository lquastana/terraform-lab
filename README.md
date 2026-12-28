# terraform-lab

Hands-on labs, a log of every session and every missed question, and the small tools I used to prepare the HashiCorp Terraform Associate exam (passed in December 2026).

## What is here

| Path | What it is |
|---|---|
| `01-local-file/` … `16-relay/` | One folder per session: one `.tf` file or module, typed by hand |
| [`PROGRESS.md`](PROGRESS.md) | Session log, quiz log, and every miss with the number of times it came back |
| [`TRAPS.md`](TRAPS.md) | The traps I kept falling into, with a picture for each |
| [`FLASHCARDS.md`](FLASHCARDS.md), [`flashcards.html`](flashcards.html) | Trap cards built only from repeated misses (the HTML page is bilingual, French and English) |
| [`SLIDES-NOTES.md`](SLIDES-NOTES.md), [`DRILL-SLIDES.md`](DRILL-SLIDES.md) | Notes and a drill on the gaps left after a video course |
| [`study-tools/`](study-tools/) | A timed mock exam, a one-hour visual course and a browser game |
| `article/img/` | Screenshots used in the write-up |

## Running the labs

Most labs only need Terraform and the `local`, `random` and `archive` providers: no cloud account, nothing to pay, nothing to clean up.

```sh
cd 01-local-file
terraform init
terraform plan
terraform apply
```

`09-hcp/`, `10-vcs/` and `16-relay/` use HCP Terraform (the free tier is enough) and expect your own organization name.

## How it was built

One rule: I type everything. An AI tutor explained, set the exercise, read what I had written and corrected it. It kept `PROGRESS.md` up to date, and the missed questions in that file became the cards, the quizzes and the games.
