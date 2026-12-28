# Study tools

Small tools made while preparing the Terraform Associate exam. Each one was built from the misses logged in [`PROGRESS.md`](../PROGRESS.md).

| Tool | What it is | Open it |
|---|---|---|
| [`mock-exam/`](mock-exam/) | A timed mock exam: 50 questions, 60 minutes, single answer, multiple answers, true or false, and code to read. A score per domain and every answer explained at the end | Double-click `mock-exam/index.html` |
| [`visual-course/`](visual-course/) | The eight exam domains in one hour, with 22 small animated diagrams and my own past mistakes explained in each domain | Double-click `visual-course/index.html` |
| [`dead-planet/`](dead-planet/) | *La planète morte*, a top-down adventure: ten mini-games across the eight domains, never a question | Double-click `dead-planet/index.html`, or see its [README](dead-planet/README.md) |

If your browser blocks something when a page is opened from a file, serve the folder instead:

```sh
python3 -m http.server 8791 --directory study-tools
# then open http://localhost:8791
```

## Good to know

- **Language.** The interface of these three tools is in French. The mock exam questions and all the Terraform code are in English.
- **Nothing is sent anywhere.** Answers, scores and saved games stay in your browser (`localStorage`).
- **Fonts.** The pages load their fonts from Google Fonts. Offline, they fall back to system fonts and still work.
- **Questions.** Every question was written from the official exam objectives and from my own mistakes. None comes from a real exam.

## Vigilance orange

[`vigilance-orange/`](vigilance-orange/) is a bigger one: a day of ops in the first person, in English, where the `terraform` you type is the real binary and everything around it (company, providers, HCP Terraform, Vault) is simulated locally. Nine hours of game, 37 exam objectives, no quiz. It needs Windows with WSL and has to be built once (Node.js and Go): see its [README](vigilance-orange/README.md).
