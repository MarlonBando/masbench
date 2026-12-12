# masbench

**masbench** is a command-line tool for benchmarking multi-agents client in AI and Multi Agent System course in DTU.
It is designed to help students evaluate the performance of their client implementations.

Course information: [Artificial Intelligence and Multi-Agent Systems](https://lifelonglearning.dtu.dk/en/compute/single-course/artificial-intelligence-and-multi-agent-systems/)

Documentation is available at [https://marlonbando.github.io/masbench/](https://marlonbando.github.io/masbench/)

## How to install masbench

Download masbench latest release at  [https://github.com/MarlonBando/masbench/releases](https://github.com/MarlonBando/masbench/releases)

if the are no release available for your machine build it from source

## Development Setup

### Prerequisites

- **Go 1.23.0 or later** (this project uses Go 1.23.0 with toolchain 1.23.11)
- **Git** for version control

### Installing Go

If you don't have Go installed, follow these steps:

#### Linux/macOS
```bash
# Download and install Go from the official website
# Visit: https://golang.org/dl/

# Or use a package manager:
# Ubuntu/Debian:
sudo apt update && sudo apt install golang-go

# macOS with Homebrew:
brew install go

# Arch Linux:
sudo pacman -S go
```

#### Windows
Download and install Go from the [official website](https://golang.org/dl/).

### Setting up the Development Environment

1. **Verify Go installation:**
   ```bash
   go version
   # Should output: go version go1.23.x linux/amd64 (or your platform)
   ```

2. **Download dependencies:**
   ```bash
   go mod download
   ```

3. **Build the project:**
   ```bash
   go build -o masbench .
   ```

4. **Run the application:**
   ```bash
   ./masbench --help
   ```

### Running the tests

The unit tests need nothing but Go:

```bash
go test ./...
```

The integration tests run the real masbench with the real server and our own client, finalboss. They need:

- **Linux or macOS**
- **Java 17 or later**
- **Git** and a checkout of the finalboss repository, which is private

Set `FINALBOSS_DIR` to the absolute path of your finalboss checkout and run:

```bash
FINALBOSS_DIR=/path/to/finalboss go test -tags integration ./integration/...
```

The tests always use the same finalboss commit, written in `integration/finalboss_commit.txt`. They read it from git, so the branch you are on and your uncommitted changes do not matter, and your checkout is not modified. If something is missing, the tests fail and tell you what to do.

CI runs both suites on every pull request and on pushes to `main`. Pull requests from forks only get the unit tests, because they cannot access finalboss.

finalboss is private and this repository is public: never commit its code, jar or levels here.
