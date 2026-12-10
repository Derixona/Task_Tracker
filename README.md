# Task Tracker [https://roadmap.sh/projects/task-tracker]

A simple command-line task manager written in Go. Add tasks, update their descriptions, track their progress, and save them locally in a JSON file.

No database, account, server, or external Go package is required.

## Features

- Add a task with a non-empty description.
- Update or delete a task using its ID.
- Mark tasks as `in-progress` or `done`.
- List all tasks or filter them by status.
- Store task IDs, descriptions, statuses, and timestamps in `task.json`.

New tasks start with the `todo` status. IDs use a format such as `TT01`, `TT02`, and `TT03`.

## Requirements

- **Go 1.26.8 or newer**, as specified in `go.mod`.
- **Git**, if you want to clone the repository.
- A terminal and a folder where you have permission to write files.

Check your Go installation:

```bash
go version
```

## Getting started

Clone the repository and open its folder:

```bash
git clone https://github.com/Derixona/Task_Tracker.git
cd Task_Tracker
```

Run the application:

```bash
go run . list
```

> Use `go run .`, not `go run main.go`. The application needs both `main.go` and `task_tracker_logic.go`.

The repository includes a `task.json` file with example data. Running commands from the repository folder reads and updates that file. Back it up before making changes you want to undo.

### Add your first task

```bash
go run . add "Buy groceries"
```

The command prints the new task's ID, for example:

```text
Task added successfully (ID:TT02)
```

The actual ID depends on the tasks already in the file. **Use the ID printed by your command** when updating, marking, or deleting a task.

Put descriptions containing spaces inside quotation marks. Otherwise, your shell splits the description into separate arguments, and the application does not combine them.

## Commands

Run commands from the repository folder when using `go run .`.

In the examples below, replace `TT01` with the ID of the task you want to change.

| Action | Command |
| --- | --- |
| Add a task | `go run . add "Buy groceries"` |
| List all tasks | `go run . list` |
| List tasks to do | `go run . list todo` |
| List tasks in progress | `go run . list in-progress` |
| List completed tasks | `go run . list done` |
| Update a description | `go run . update TT01 "Buy groceries and milk"` |
| Mark a task as in progress | `go run . in-progress TT01` |
| Mark a task as done | `go run . mark-done TT01` |
| Delete a task | `go run . delete TT01` |

Task IDs are matched without regard to case: `TT01` and `tt01` refer to the same task. Use the action names exactly as shown.

### Example output

```text
[TT01] (todo) Buy groceries
[TT02] (in-progress) Write the project README
[TT03] (done) Review the code
```

Each line shows `[ID] (status) description`. When the list is empty, or no tasks match a valid filter, the application prints:

```text
No task found!
```

### Status values

| Status | Meaning |
| --- | --- |
| `todo` | The task has been added but has not been started. |
| `in-progress` | Work on the task has started. |
| `done` | The task is complete. |

The command to start a task is **`in-progress`**, not `mark-in-progress`. There is currently no command to reset a task to `todo`.

## Build and run a standalone executable

Build from the repository folder:

```bash
go build -o task-tracker .
```

Then run the executable without `go run`:

```bash
./task-tracker add "Read a book"
./task-tracker list
```

On Windows, build and run it as:

```powershell
go build -o task-tracker.exe .
.\task-tracker.exe list
```

The executable still reads and writes `task.json` in your **current working folder**, not necessarily the folder containing the executable.

To keep a separate task list on macOS or Linux, you can run the built executable from another folder:

```bash
# Run this from the cloned Task_Tracker folder after building.
TRACKER="$(pwd)/task-tracker"
mkdir -p "$HOME/task-tracker-data"
cd "$HOME/task-tracker-data"
"$TRACKER" list
"$TRACKER" add "Plan the week"
```

A missing `task.json` is created automatically when tasks are loaded. Creating a separate task list this way does not overwrite the repository's example file.

## Data storage

Tasks are saved in `task.json` as a JSON array. A task has the following structure:

```json
[
  {
    "id": "TT01",
    "description": "Buy groceries",
    "status": "todo",
    "time_created": "2026-12-07T09:00:00Z",
    "time_updated": "2026-12-07T09:00:00Z"
  }
]
```

The timestamps above are examples. The application records the current time when you create a task and changes `time_updated` when you update its description or status.

### Keep your task data safe

- Back up `task.json` before deleting tasks or editing the file manually. There is no undo command.
- If the JSON becomes invalid, restore a backup or repair the file before continuing. Do not replace it with `[]` unless you intend to start with an empty list.
- Avoid running multiple commands against the same file at the same time. File locking and atomic writes are not implemented, so concurrent updates may overwrite each other.
- The file is plain text, not encrypted. Do not use it to store passwords or other sensitive information.
- Your personal tasks can appear as changes to the tracked `task.json` file. Review them before committing or pushing to GitHub.

## Project structure

```text
Task_Tracker/
├── main.go                # Reads command-line arguments and selects an action
├── task_tracker_logic.go  # Task model, JSON storage, IDs, and task operations
├── task.json              # Task data; includes example data in the repository
├── go.mod                 # Go module name and required Go version
└── README.md              # Setup and usage guide
```

## Development checks

From the repository folder, run:

```bash
go build ./...
go vet ./...
go test ./...
```

The repository currently has **no automated test files**. `go test ./...` checks that the package can be compiled for testing; it does not verify the task workflow by itself.

For a manual check, use a separate task-data folder, then:

1. Add a task and note its ID.
2. Confirm that it appears under `list todo`.
3. Update its description and check the saved text.
4. Mark it as `in-progress`, then as `done`, checking each status filter.
5. Delete it and confirm that it is no longer listed.
6. Try an empty description, an unknown task ID, and an invalid status filter.

## Troubleshooting and current limitations

| Problem | What to check |
| --- | --- |
| `go` is not recognised or found | Install a supported Go version and make sure it is on your `PATH`. |
| Functions appear undefined when running `main.go` | Run `go run .` so both Go source files are included. |
| Only the first word of a description is saved | Put the full description inside quotation marks. |
| `Task ID ... not found` | Run `list`, then use an ID shown in the output. |
| `invalid status filter` | Use `todo`, `in-progress`, or `done`. |
| A command seems to do nothing | Check the command table and supply all required arguments. Some missing arguments currently produce no message. |
| `in-progress` crashes without an ID | Always supply an ID: `go run . in-progress TT01`. Its missing-argument check currently needs fixing. |
| Your tasks seem to have disappeared | Check the folder you ran the command from; each working folder has its own `task.json`. |
| A file cannot be read or written | Check the working folder, file permissions, and available disk space. Back up the data before changing it. |

Additional limitations in the current code:

- The built-in usage message is incomplete. Use the command table in this README as the reference.
- Some errors are printed without a non-zero exit code. Do not rely on exit codes alone in scripts.
- `update` and `delete` may print a success message even after a write error. Check the saved file if a storage error appears.
- IDs are generated from the highest ID still present. Deleting the highest-numbered task can allow its ID to be reused later.

## Contributing

Improvements are welcome. Useful areas to work on include automated tests, clearer help and argument validation, reliable error handling, safer file writes, and configurable storage paths.

Keep changes focused, explain the behaviour you changed, and include tests where possible. Do not include personal task data in a contribution.

## License

No license file is currently included in this repository. Ask the repository owner about licensing terms before redistributing or reusing the code beyond what applicable law permits.
