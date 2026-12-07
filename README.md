# Laravel for Go vs Laravel for PHP (Octane) — 1M Excel Import & HTTP Benchmark

Reproducible benchmark comparing **Laravel for Go** (`go.laravel.com v0.2.0`) against **Laravel 13 for PHP + Octane (FrankenPHP)** using the same MySQL 8.4 database and the same 1,000,000-row `.xlsx` dataset.

## Benchmark Results (Apple Silicon `darwin/arm64`)

Environment:
- **OS / Arch**: macOS `darwin/arm64`
- **Go**: `go1.27.3` (`go.laravel.com v0.2.0` + `excelize/v2` streaming)
- **PHP**: `PHP 8.6.0` + **FrankenPHP v1.14.0** (4 workers, `route:cache` enabled) + `openspout/openspout` streaming
- **Database**: MySQL `8.4` (Docker/Colima, `--innodb-buffer-pool-size=1G`)
- **HTTP Load Tool**: `oha -z 10s -c 64`

| Metric | Laravel for Go | Laravel for PHP (Octane) | Comparison |
| :--- | :--- | :--- | :--- |
| **1M Rows Excel → MySQL Import** (`batch=1000`) | **22.72s** | **65.26s** | **~2.87x faster** |
| **Import Peak RSS Memory** (`/usr/bin/time -l`) | **36.1 MB** (`37,863,424 B`) | **63.4 MB** (`66,437,120 B`) | **~1.75x lower** |
| **HTTP Throughput** (`/api/version`, `oha -z 10s -c 64`) | **64,602 req/s** (`p50: 0.80ms`) | **6,630 req/s** (`p50: 9.57ms`) | **~9.74x faster** |
| **HTTP Server RSS Memory** (under load) | **46.5 MB** (`47,600 KB`) | **129.8 MB** (`132,912 KB` FrankenPHP) | **~2.8x lower** |

### Key Takeaways
1. **PHP + OpenSpout held up well on memory**: Streaming XML parsing kept PHP's peak RSS flat at **63.4 MB** for 1,000,000 rows. Go is faster primarily due to compiled XML parsing and lower CPU instructions (`345B` vs `1,106B` instructions retired).
2. **Don't block HTTP requests for 20–65s imports in production**: Use a background queue/worker. Go's advantage in production shows up as shorter job execution times and smaller worker memory footprints.

## Structure

- [`gen_xlsx/`](./gen_xlsx/main.go) — Generates `data_1m.xlsx` (1,000,000 rows, 9 columns, ~46.4 MB) using `excelize` `StreamWriter`.
- [`app-go/`](./app-go) — Laravel for Go (`v0.2.0`) app with `import:excel` command and `/api/version` endpoint.
- [`app-php/`](./app-php) — Laravel 13 PHP app with `import:excel` (`openspout/openspout`) and `/api/version` endpoint.
- [`run_benchmark.sh`](./run_benchmark.sh) — End-to-end script to start MySQL, generate the 1M-row `.xlsx`, run both imports, and run `oha` HTTP benchmarks.

## Reproduce Locally

Prerequisites: `go` (>= 1.27), `php`, `composer`, `frankenphp`, `docker`, `oha`.

```bash
./run_benchmark.sh
```
