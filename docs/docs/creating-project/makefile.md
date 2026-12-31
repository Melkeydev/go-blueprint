## Makefile Project Management

Makefile is designed for building, running, and testing a Go project. It includes support for advanced options like HTMX and Tailwind CSS, and handles OS-specific operations for Unix-based systems (Linux/macOS) and Windows.

## Targets

***`all`***

The default target that builds and test the application by running the `build` and `test` target.

***`templ-install`***

This target installs the Go-based templating tool, `templ`, if it is not already installed. It supports:

- **Unix-based systems**: Prompts the user to install `templ` if it is missing.
- **Windows**: Uses PowerShell to check for and install `templ`.

***`tailwind-install`***

This target downloads and sets up `tailwindcss`, depending on the user's operating system:

- **Linux**: Downloads the Linux binary.
- **macOS**: Downloads the macOS binary.
- **Windows**: Uses PowerShell to download the Windows executable.

***`build`***

Builds the Go application and generates assets with `templ` and `tailwind`, if the corresponding advanced options are enabled:

- Uses `templ` to generate templates.
- Runs `tailwindcss` to compile CSS.

***`run`***

Runs the Go application by executing the `cmd/api/main.go` file and npm install with run dev if React flag is used.

***`dev`***

Run `make dev` to start the project's PostgreSQL, MySQL, MongoDB, Redis, or ScyllaDB service and run the Go server locally with Air. SQLite and projects without a database do not need a container and can use `make watch` directly.

This target requires Docker Compose with `up --wait` support. It starts only the database and runs `make watch` once the database passes its health check. If startup fails, Air does not start.

With the Docker option enabled, the local server connects to the published database port on localhost without changing the container address in `.env`. The app and frontend containers are not started. Press Ctrl+C to stop Air. The database stays available between runs. Use `make docker-down` to stop the project's Compose services.

***`docker-run`*** and ***`docker-down`***

These targets manage a database container:

- **Unix-based systems**: Tries Docker Compose V2 first, falls back to V1 if needed.
- **Windows**: Uses Docker Compose without version fallback.

***`test`***

Runs unit tests for the application using `go test`.

***`itest`***

Runs integration tests if a database, with the exception of SQLite, is used.

***`clean`***

Removes the compiled binary (`main` or `main.exe` depending on the OS).

***`watch`***

Enables live reload for the project using the `air` tool:

- **Unix-based systems**: Checks if `air` is installed and prompts for installation if missing.
- **Windows**: Uses PowerShell to manage `air` installation and execution.

