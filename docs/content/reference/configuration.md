---
title: "Configuration"
description: "Environment variables, defaults, and the data directory."
weight: 20
---

webtoon needs almost no configuration: it runs anonymously against public
data out of the box. The settings below let you tune politeness and storage.

## Defaults

| Setting | Default | Flag |
|---|---|---|
| Requests | paced and retried on 429/5xx | `--rate`, `--retries` |
| Per-request timeout | 30s | `--timeout` |
| On-disk cache | under the data directory | `--no-cache` to bypass |

## The data directory

Caches and any record store live under one data directory, chosen in this order:

1. `--data-dir`
2. `WEBTOON_DATA_DIR`
3. `$XDG_DATA_HOME/webtoon`
4. `~/.local/share/webtoon`

## Environment variables

Every flag has an environment fallback, prefixed `WEBTOON_` in
upper case with dashes as underscores. For example:

```bash
export WEBTOON_RATE=1s        # same as --rate 1s
export WEBTOON_DATA_DIR=~/data/webtoon
```

Flags win over environment variables, which win over the built-in defaults.

## Sending records to a store

`--db` tees every emitted record into a store as a side effect of reading, so a
session fills a local database without a separate import step:

```bash
webtoon page <path> --db out.db        # SQLite file
webtoon page <path> --db 'postgres://...'
```
