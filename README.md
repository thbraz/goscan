# goscan

[![Go](https://github.com/thbraz/goscan/actions/workflows/go.yml/badge.svg)](https://github.com/thbraz/goscan/actions/workflows/go.yml)
![Status](https://img.shields.io/badge/status-in%20development-yellow)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Concurrent TCP port scanner, written in pure Go.

> 🚧 Study project in development.

## Goals

Learn hands-on:

- Go fundamentals and best practices
- Concurrency with goroutines and channels
- Networking and protocols (TCP)
- CI with GitHub Actions

## Features

- TCP port scan of a single host
- Up to 500 simultaneous connections
- Port limit with `-p` (e.g. `-p 1024` scans ports 1 to 1024)
- Connection timeout with `-t` (e.g. `-t 1` define timeout to 1 second)
- Shows open ports and total elapsed time

## Usage

```bash
goscan [-p N] [-t N] <host>
```

Example:

```bash
goscan -p 1024 -t 1 127.0.0.1
```

## How it works

goscan tries to open a TCP connection on each port. If the connection is accepted, the port is open. This is the same scan type as Nmap's `-sT`.

To be fast, each port is tested in its own goroutine. A channel with capacity 500 limits how many run at the same time, and a `sync.WaitGroup` waits for all of them to finish.

## Structure

```text
cmd/goscan/         # Entry point
internal/cli/       # Arguments and output
internal/scanner/   # Scan logic
```

## Tests and CI

```bash
go test ./...
```

On every push to `main`, GitHub Actions builds the project and runs the tests.

## Next steps

- [X] Connection timeout
- [ ] Port ranges and lists
- [ ] JSON output
- [ ] Scan types, such as SYN scan (`-sS`)

## License

[MIT](LICENSE)
