# Shell Starter Go Refactoring

This project has been refactored to improve modularity and maintainability.

## Directory Structure

The code has been organized into the following structure:

- **`app/main.go`**: 
  The entry point of the application. It handles the REPL loop, input reading, and redirection logic.

- **`app/internal/command`**: 
  Contains the command registry and built-in command handlers.
  - `registry.go` / `command.go`: Defines `CmdFunc`, the `Commands` map, and registers handlers.
  - Handlers: `HandleEcho`, `HandleExit`, `HandleType`, `HandlePwd`, `HandleCd`.

- **`app/internal/parser`**: 
  Contains the command line parsing logic.
  - `parser.go`: Implements the `StateMachine` for parsing arguments with support for quotes and escapes.

- **`app/internal/utils`**: 
  Contains utility functions.
  - `path.go`: Implements `FindFileInPath` for locating executables in the system PATH.

## Usage

### Build

```bash
go build -o shell.exe app/main.go
```

### Run

```bash
./shell.exe
```

## Dependencies

Run `go mod tidy` to ensure all dependencies are resolved.
