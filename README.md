# mquery

A terminal UI for querying MongoDB using collection indexes — pick an index, fill in conditions, see results. Similar to the DynamoDB web console experience but for MongoDB, in your terminal.

## Install

```
go install github.com/ignacio/mquery@latest
```

Or build from source:

```
git clone https://github.com/ignacio/mquery.git
cd mquery
go build -o mquery .
```

## Usage

```
# Connect via flag
mquery --uri mongodb://localhost:27017

# Connect via environment variable
export MONGODB_URI=mongodb://localhost:27017
mquery

# No URI — prompts interactively
mquery
```

## How it works

mquery walks you through a series of steps:

1. **Connect** — enter a MongoDB URI (or connect automatically via `--uri`/`MONGODB_URI`)
2. **Select database** — pick from the list of databases
3. **Select collection** — pick a collection
4. **Select index** — pick an index (shown as `name: field1 (asc), field2 (desc) [unique]`)
5. **Build query** — for each index field, choose an operator and value
6. **View results** — paginated table with all document fields

Press `esc` at any step to go back. Forms are re-created on back-navigation so you start fresh.

### Smart value inputs

For each index field, mquery runs `Distinct()` to check cardinality. If a field has fewer than 100 distinct values, you get a filterable dropdown. Otherwise you get a free-text input.

### Type inference

Values you enter are automatically parsed as the appropriate BSON type:

- 24-character hex strings → ObjectID
- `true`/`false` → bool
- `null` → nil
- Integers and floats → numeric types
- Everything else → string

### Results controls

| Key | Action |
|-----|--------|
| `n` | Next page |
| `p` | Previous page |
| `c` | Copy filter as JSON to clipboard |
| `esc` | Back to query builder |
| `q` | Quit |

Results are paginated at 50 documents per page. Queries always use `SetHint()` to force the selected index.

## Requirements

- Go 1.21+
- A running MongoDB instance
