# Exam Assistant Backend

## Requirements

- Go 1.25+
- PostgreSQL 12+

## Setup

1. Copy `.env.example` to `.env` and fill in your credentials.
   ```bash
   cp .env.example .env
   ```

2. Configure AI and OCR runtime via `.env`.
   - `LLM_PROVIDER=glm` uses `BIGMODEL_API_KEY` / `GLM_API_KEY` with `GLM_MODEL=glm-4.7`
   - `LLM_PROVIDER=doubao` uses `DOUBAO_API_KEY` with `DOUBAO_MODEL`
   - `OCR_PROVIDER=bigmodel` uses the BigModel OCR endpoint for images and PDF page OCR fallback
   - `OCR_PROVIDER=local` falls back to local `tesseract`
   - `TTS_PROVIDER=windows_sapi` uses Windows `System.Speech` to generate local `.wav` audio files for vocabulary

3. Initialize the database by executing the SQL migrations.

### Database Initialization

To initialize the database, you need to execute the SQL script located in `migrations/001_init.sql`.

#### Using `psql` command line:

```bash
# First create the database (if not exists)
createdb -U postgres exam_assistant_dev

# Run the migration script
psql -U postgres -d exam_assistant_dev -f migrations/001_init.sql
```

#### Using a Database GUI Client (e.g. pgAdmin, DBeaver, DataGrip):

1. Connect to your PostgreSQL server.
2. Create a new database named `exam_assistant_dev` (or the one you configured in `.env`).
3. Open `migrations/001_init.sql` and run all statements.

## Running the Server

```bash
go run main.go
```

The server will start on port 8080 (or the port specified in `.env`). You can test it by visiting `http://localhost:8080/api/ping`.

## Vocabulary Commands

### Import a PDF or other supported file into vocabulary

```bash
go run ./cmd/import_vocabulary_file "C:\path\to\vocabulary.pdf" junior true
```

Arguments:
- `file-path`: required, local file path
- `school-stage`: optional, defaults from folder name or `junior`
- `enable-enrichment`: optional, defaults to `true`

### Generate audio for the first 10 vocabulary entries

```bash
go run ./cmd/generate_vocabulary_audio 10 true
```

Arguments:
- `limit`: optional, defaults to `10`
- `includeExamples`: optional, defaults to `true`

Generated audio files are stored under `backend/storage/audio/vocabulary/`.

The backend serves generated vocabulary audio over HTTP at:

```text
GET /api/vocabulary/audio/<relative-path-under-storage/audio/vocabulary>
```

Example:

```text
/api/vocabulary/audio/entry_10/word_us.wav
```

Vocabulary detail responses keep the local `audio_assets[].storage_path` for server-side workflows and also expose `audio_assets[].public_url` when the generated file exists, so clients can fetch the audio directly over HTTP.

## Development Constraints

**IMPORTANT:** All development must strictly adhere to the project specifications defined in `../docs/PROJECT_SPEC.md`. Please read the constraints before writing any code.
