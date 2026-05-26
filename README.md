# JobTracker

Local CLI tool for tracking job applications. Go + SQLite.

## Install

```
git clone https://github.com/timbec/jobtracker
cd jobtracker
go mod tidy
go build -o jt .
```

## Usage

**Log a job:**
```
$ ./jt add
Title: Software Engineer
Company: Axios
Source [Upwork/LinkedIn/Bandana/Direct/Other]: Bandana
URL (optional): https://axios.com/jobs/123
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

## Config

Set `JOBTRACKER_DB` to use a custom database path (default: `./jobtracker.db`).
