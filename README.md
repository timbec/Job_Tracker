# JobTracker

Local CLI tool for tracking job applications. Go + SQLite.

## Install

```
git clone https://github.com/timbec/jobtracker
cd jobtracker
go mod tidy


```

## Usage

**Log a job:**
```
$ ./jt add
Title: Software Engineer
Company: Axios
Source [Upwork/LinkedIn/Bandana/Direct/Greenhouse/Lever/Ashby/HN/Other]: Bandana
URL (optional): https://axios.com/jobs/123
Location (optional): New York, NY
Description (optional; finish with a line containing only .):
Software Engineer posting details...
.
Date posted (optional, YYYY-MM-DD): 2026-04-23
Decision [apply/skip/maybe]: apply
Reason: Strong media background match
Notes (optional): Apply ASAP
✓ Job #1 logged.
```

**List jobs:**
```
$ jt list
$ jt list --decision apply --outcome pending
$ jt list --source LinkedIn --limit 10
```

**Update outcome/notes:**
```
$ jt update 1
```

**Stats:**
```
$ jt stats
```

**Search:**
```
$ jt search "golang"
```

**Fetch job postings:**
```
$ jt fetch
$ jt fetch --workers 3
```

**Extract skills from job descriptions:**
```
$ jt extract
$ jt extract --all
```

`jt fetch` also extracts skills from newly added postings. The skill dictionary is
loaded from `./skills.json` by default; set `JOBTRACKER_SKILLS` to use another
dictionary file. Dictionary entries and aliases are synchronized on each
extraction or fetch run.

**See common skills across extracted postings:**
```
$ jt skills --limit 15
$ jt skills --category language --since 30d --source Greenhouse
$ jt skills --company stripe --title backend --with Go
```

Skill statistics include only postings marked as processed by extraction.
Source, date, company, title, and `--with` filters apply to postings before
counting. `--category` limits which skills are displayed.

## Config

Set `JOBTRACKER_DB` to use a custom database path (default: `./jobtracker.db`).
`sources.json` lists Greenhouse boards to fetch and is tracked in the repository.
Set `JOBTRACKER_SOURCES` to use a different config file (default: `./sources.json`).
Set `JOBTRACKER_SKILLS` to use a different skill dictionary (default: `./skills.json`).
The included Greenhouse, Lever, and Ashby board slugs were checked against their
public jobs APIs.

```json
[
  {"source": "Greenhouse", "slug": "stripe"},
  {"source": "Greenhouse", "slug": "cloudflare"}
]
```
