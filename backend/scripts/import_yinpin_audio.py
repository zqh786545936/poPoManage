#!/usr/bin/env python3
from __future__ import annotations

import argparse
import io
import json
import math
import os
import re
import shutil
import subprocess
import sys
import tempfile
import urllib.request
import wave
import zipfile
from dataclasses import dataclass
from datetime import datetime
from difflib import SequenceMatcher
from pathlib import Path
from typing import Iterable

import imageio_ffmpeg
import numpy as np
import psycopg
import soundfile as sf
from dotenv import dotenv_values
from psycopg.types.json import Jsonb
from vosk import KaldiRecognizer, Model, SetLogLevel


SCRIPT_PATH = Path(__file__).resolve()
BACKEND_ROOT = SCRIPT_PATH.parents[1]
REPO_ROOT = SCRIPT_PATH.parents[2]
DEFAULT_SOURCE_DIR = REPO_ROOT / "yinpin"
DEFAULT_STORAGE_ROOT = BACKEND_ROOT / "storage"
DEFAULT_OUTPUT_ROOT = DEFAULT_STORAGE_ROOT / "audio" / "vocabulary"
DEFAULT_LOG_DIR = DEFAULT_STORAGE_ROOT / "logs"
DEFAULT_MODEL_DIR = DEFAULT_STORAGE_ROOT / "models" / "vosk-model-small-en-us-0.15"
DEFAULT_MODEL_ZIP = DEFAULT_STORAGE_ROOT / "models" / "vosk-model-small-en-us-0.15.zip"
DEFAULT_MODEL_URL = "https://alphacephei.com/vosk/models/vosk-model-small-en-us-0.15.zip"
DEFAULT_ENV_PATH = BACKEND_ROOT / ".env"

WORD_AUDIO_TYPE = "word_pronunciation"
WORD_AUDIO_ACCENT = "us"
WORD_AUDIO_PROVIDER = "yinpin_import"
WORD_AUDIO_VOICE = "local_teacher_style"

LOOKAHEAD_WINDOW = 100
MIN_IMPORT_SCORE = 0.30
MIN_STRONG_SCORE = 0.50
SKIP_PAIR_PENALTY = -0.35
SKIP_ENTRY_PENALTY = -0.18

FFMPEG = imageio_ffmpeg.get_ffmpeg_exe()


@dataclass
class VocabularyEntry:
    index: int
    entry_id: int
    lemma: str


@dataclass
class PairSegment:
    pair_index: int
    start_sample: int
    end_sample: int
    single_start_sample: int
    single_end_sample: int
    sample_rate: int
    audio: np.ndarray
    single_audio: np.ndarray
    raw_transcript: str = ""
    normalized_transcript: str = ""

    @property
    def duration_ms(self) -> int:
        return int(round((self.single_end_sample - self.single_start_sample) * 1000 / self.sample_rate))

    @property
    def combined_duration_ms(self) -> int:
        return int(round((self.end_sample - self.start_sample) * 1000 / self.sample_rate))


@dataclass
class AlignmentResult:
    pair_index: int
    entry_index: int | None
    score: float | None


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Import local yinpin word audio into vocabulary_audio_assets.")
    parser.add_argument("--env-file", default=str(DEFAULT_ENV_PATH))
    parser.add_argument("--source-dir", default=str(DEFAULT_SOURCE_DIR))
    parser.add_argument("--output-root", default=str(DEFAULT_OUTPUT_ROOT))
    parser.add_argument("--model-dir", default=str(DEFAULT_MODEL_DIR))
    parser.add_argument("--model-zip", default=str(DEFAULT_MODEL_ZIP))
    parser.add_argument("--model-url", default=DEFAULT_MODEL_URL)
    parser.add_argument("--report-path", default="")
    parser.add_argument("--start-day", type=int, default=1)
    parser.add_argument("--end-day", type=int, default=40)
    return parser.parse_args()


def log(message: str) -> None:
    print(message, flush=True)


def normalize_text(value: str) -> str:
    return "".join(ch for ch in (value or "").lower() if ch.isalpha())


def normalize_pair_text(value: str) -> str:
    parts = [part for part in re.split(r"\s+", (value or "").strip().lower()) if part and part != "[unk]"]
    if not parts:
        return ""

    deduped: list[str] = []
    for part in parts:
        if not deduped or deduped[-1] != part:
            deduped.append(part)

    if len(deduped) == 1:
        return deduped[0]
    return deduped[-1]


def similarity_score(transcript: str, lemma: str) -> float:
    transcript_norm = normalize_text(normalize_pair_text(transcript))
    lemma_norm = normalize_text(lemma)
    if not transcript_norm or not lemma_norm:
        return -0.35

    ratio = SequenceMatcher(None, transcript_norm, lemma_norm).ratio()
    bonus = 0.75 if transcript_norm == lemma_norm else 0.0
    return ratio - 0.45 + bonus


def ensure_vosk_model(model_dir: Path, zip_path: Path, model_url: str) -> None:
    if model_dir.exists():
        return

    model_dir.parent.mkdir(parents=True, exist_ok=True)
    log(f"Downloading Vosk model: {model_url}")
    with urllib.request.urlopen(model_url, timeout=120) as response, zip_path.open("wb") as target:
        shutil.copyfileobj(response, target)

    log(f"Extracting model to {model_dir.parent}")
    with zipfile.ZipFile(zip_path, "r") as archive:
        archive.extractall(model_dir.parent)

    if not model_dir.exists():
        raise RuntimeError(f"Model extraction completed but directory is missing: {model_dir}")


def load_settings(env_file: Path) -> dict[str, str]:
    settings = dotenv_values(env_file)
    required_keys = ["DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME"]
    missing = [key for key in required_keys if not settings.get(key)]
    if missing:
        raise RuntimeError(f"Missing DB settings in {env_file}: {', '.join(missing)}")
    return {key: str(value) for key, value in settings.items() if value is not None}


def connect_db(settings: dict[str, str]) -> psycopg.Connection:
    return psycopg.connect(
        host=settings["DB_HOST"],
        port=settings["DB_PORT"],
        user=settings["DB_USER"],
        password=settings["DB_PASSWORD"],
        dbname=settings["DB_NAME"],
        autocommit=False,
    )


def load_vocabulary_entries(conn: psycopg.Connection) -> list[VocabularyEntry]:
    with conn.cursor() as cur:
        cur.execute(
            """
            SELECT id, lemma
            FROM vocabulary_entries
            WHERE entry_type = 'word'
            ORDER BY id ASC
            """
        )
        rows = cur.fetchall()

    return [VocabularyEntry(index=index, entry_id=row[0], lemma=row[1]) for index, row in enumerate(rows)]


def list_audio_files(source_dir: Path, start_day: int, end_day: int) -> list[Path]:
    all_files = []
    for path in source_dir.glob("*.mp3"):
        match = re.search(r"day-(\d+)", path.name, re.IGNORECASE)
        if not match:
            continue
        day = int(match.group(1))
        if start_day <= day <= end_day:
            all_files.append((day, path))
    return [path for _, path in sorted(all_files, key=lambda item: item[0])]


def day_number_from_name(path: Path) -> int:
    match = re.search(r"day-(\d+)", path.name, re.IGNORECASE)
    if not match:
        raise ValueError(f"Unable to parse day number from file name: {path.name}")
    return int(match.group(1))


def decode_audio(input_path: Path) -> tuple[np.ndarray, int]:
    with tempfile.TemporaryDirectory() as temp_dir:
        ascii_source = Path(temp_dir) / "source.mp3"
        wav_path = Path(temp_dir) / "source.wav"
        shutil.copyfile(input_path, ascii_source)
        subprocess.run(
            [FFMPEG, "-y", "-i", str(ascii_source), "-ac", "1", "-ar", "16000", str(wav_path)],
            check=True,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
        )
        audio, sample_rate = sf.read(str(wav_path), dtype="float32")
    return audio, sample_rate


def split_into_pairs(audio: np.ndarray, sample_rate: int) -> list[PairSegment]:
    frame = int(sample_rate * 0.02)
    hop = int(sample_rate * 0.01)
    min_active = int(0.16 / 0.01)
    min_silence = int(0.22 / 0.01)
    padding = int(0.08 * sample_rate)
    minimum_len = int(0.18 * sample_rate)

    rms: list[float] = []
    for start in range(0, len(audio) - frame, hop):
        window = audio[start : start + frame]
        rms.append(float(math.sqrt(float(np.mean(np.square(window))) + 1e-12)))

    if not rms:
        return []

    db_values = 20 * np.log10(np.maximum(np.array(rms), 1e-8))
    threshold = np.percentile(db_values, 45)
    active = db_values > threshold

    segments: list[tuple[int, int]] = []
    idx = 0
    while idx < len(active):
        if not active[idx]:
            idx += 1
            continue

        start = idx
        while idx < len(active) and active[idx]:
            idx += 1
        end = idx

        if end - start < min_active:
            continue

        while idx < len(active):
            silence_start = idx
            while idx < len(active) and not active[idx]:
                idx += 1
            silence_end = idx

            if silence_end - silence_start > min_silence or idx >= len(active):
                end = silence_start
                break

            next_active_start = idx
            while idx < len(active) and active[idx]:
                idx += 1
            if idx - next_active_start >= min_active:
                end = idx
            else:
                end = silence_start
                break

        start_sample = max(0, start * hop - padding)
        end_sample = min(len(audio), end * hop + frame + padding)
        if end_sample - start_sample >= minimum_len:
            segments.append((start_sample, end_sample))

    merged: list[list[int]] = []
    for start_sample, end_sample in segments:
        if not merged or start_sample > merged[-1][1]:
            merged.append([start_sample, end_sample])
        else:
            merged[-1][1] = max(merged[-1][1], end_sample)

    pairs: list[PairSegment] = []
    for pair_idx, pair_start in enumerate(range(0, len(merged) - 1, 2), start=1):
        start_sample = merged[pair_start][0]
        end_sample = merged[pair_start + 1][1]
        single_start_sample = merged[pair_start][0]
        single_end_sample = merged[pair_start][1]
        pairs.append(
            PairSegment(
                pair_index=pair_idx,
                start_sample=start_sample,
                end_sample=end_sample,
                single_start_sample=single_start_sample,
                single_end_sample=single_end_sample,
                sample_rate=sample_rate,
                audio=audio[start_sample:end_sample],
                single_audio=audio[single_start_sample:single_end_sample],
            )
        )

    return pairs


def build_day_grammar(entries: Iterable[VocabularyEntry]) -> str:
    allowed: list[str] = []
    seen: set[str] = set()
    for entry in entries:
        key = entry.lemma.strip().lower()
        if not key or key in seen:
            continue
        allowed.append(key)
        seen.add(key)
    return json.dumps(allowed + ["[unk]"], ensure_ascii=False)


def transcribe_pairs(pairs: list[PairSegment], grammar: str, model: Model) -> None:
    for pair in pairs:
        buffer = io.BytesIO()
        sf.write(buffer, pair.audio, pair.sample_rate, format="WAV", subtype="PCM_16")
        buffer.seek(0)
        with wave.open(buffer, "rb") as wav_file:
            recognizer = KaldiRecognizer(model, wav_file.getframerate(), grammar)
            while True:
                chunk = wav_file.readframes(4000)
                if not chunk:
                    break
                recognizer.AcceptWaveform(chunk)

            result = json.loads(recognizer.FinalResult())
        pair.raw_transcript = (result.get("text") or "").strip()
        pair.normalized_transcript = normalize_pair_text(pair.raw_transcript)


def align_pairs(pairs: list[PairSegment], entries: list[VocabularyEntry]) -> list[AlignmentResult]:
    pair_count = len(pairs)
    entry_count = len(entries)
    dp = [[0.0] * (entry_count + 1) for _ in range(pair_count + 1)]
    backtrack = [[0] * (entry_count + 1) for _ in range(pair_count + 1)]

    for pair_idx in range(1, pair_count + 1):
        dp[pair_idx][0] = dp[pair_idx - 1][0] + SKIP_PAIR_PENALTY
        backtrack[pair_idx][0] = 1

    for entry_idx in range(1, entry_count + 1):
        dp[0][entry_idx] = dp[0][entry_idx - 1] + SKIP_ENTRY_PENALTY
        backtrack[0][entry_idx] = 2

    for pair_idx in range(1, pair_count + 1):
        for entry_idx in range(1, entry_count + 1):
            score = similarity_score(pairs[pair_idx - 1].raw_transcript, entries[entry_idx - 1].lemma)
            options = [
                (dp[pair_idx - 1][entry_idx - 1] + score, 0),
                (dp[pair_idx - 1][entry_idx] + SKIP_PAIR_PENALTY, 1),
                (dp[pair_idx][entry_idx - 1] + SKIP_ENTRY_PENALTY, 2),
            ]
            best_score, best_move = max(options, key=lambda item: item[0])
            dp[pair_idx][entry_idx] = best_score
            backtrack[pair_idx][entry_idx] = best_move

    pair_idx = pair_count
    entry_idx = entry_count
    aligned: list[AlignmentResult] = []
    while pair_idx > 0 or entry_idx > 0:
        move = backtrack[pair_idx][entry_idx]
        if pair_idx > 0 and entry_idx > 0 and move == 0:
            score = similarity_score(pairs[pair_idx - 1].raw_transcript, entries[entry_idx - 1].lemma)
            aligned.append(AlignmentResult(pair_index=pair_idx - 1, entry_index=entry_idx - 1, score=score))
            pair_idx -= 1
            entry_idx -= 1
        elif pair_idx > 0 and (entry_idx == 0 or move == 1):
            aligned.append(AlignmentResult(pair_index=pair_idx - 1, entry_index=None, score=None))
            pair_idx -= 1
        else:
            entry_idx -= 1

    aligned.reverse()
    return aligned


def export_pair_audio(output_root: Path, entry_id: int, pair: PairSegment) -> Path:
    target_dir = output_root / f"entry_{entry_id}"
    target_dir.mkdir(parents=True, exist_ok=True)
    target_path = (target_dir / "word_yinpin_us.wav").resolve()
    sf.write(str(target_path), pair.single_audio, pair.sample_rate, format="WAV", subtype="PCM_16")
    return target_path


def upsert_audio_asset(
    conn: psycopg.Connection,
    entry: VocabularyEntry,
    pair: PairSegment,
    storage_path: Path,
    day_number: int,
    source_file_name: str,
    score: float,
) -> None:
    metadata = {
        "source": "yinpin_import",
        "source_file": source_file_name,
        "day_number": day_number,
        "pair_index": pair.pair_index,
        "pair_duration_ms": pair.duration_ms,
        "combined_pair_duration_ms": pair.combined_duration_ms,
        "transcript_raw": pair.raw_transcript,
        "transcript_normalized": pair.normalized_transcript,
        "match_score": round(score, 4),
        "model": "vosk-model-small-en-us-0.15",
        "exported_repetition": 1,
        "original_repetition_count": 2,
    }

    with conn.cursor() as cur:
        cur.execute(
            """
            SELECT id
            FROM vocabulary_audio_assets
            WHERE entry_id = %s
              AND example_id IS NULL
              AND audio_type = %s
              AND accent = %s
            LIMIT 1
            """,
            (entry.entry_id, WORD_AUDIO_TYPE, WORD_AUDIO_ACCENT),
        )
        row = cur.fetchone()

        if row:
            cur.execute(
                """
                UPDATE vocabulary_audio_assets
                SET voice_name = %s,
                    text_content = %s,
                    storage_path = %s,
                    file_format = 'wav',
                    duration_ms = %s,
                    provider = %s,
                    status = 'success',
                    error_message = '',
                    metadata = %s,
                    updated_at = NOW()
                WHERE id = %s
                """,
                (
                    WORD_AUDIO_VOICE,
                    entry.lemma,
                    str(storage_path),
                    pair.duration_ms,
                    WORD_AUDIO_PROVIDER,
                    Jsonb(metadata),
                    row[0],
                ),
            )
            return

        cur.execute(
            """
            INSERT INTO vocabulary_audio_assets (
                entry_id,
                example_id,
                audio_type,
                accent,
                voice_name,
                text_content,
                storage_path,
                file_format,
                duration_ms,
                provider,
                status,
                error_message,
                metadata,
                created_at,
                updated_at
            )
            VALUES (
                %s,
                NULL,
                %s,
                %s,
                %s,
                %s,
                %s,
                'wav',
                %s,
                %s,
                'success',
                '',
                %s,
                NOW(),
                NOW()
            )
            """,
            (
                entry.entry_id,
                WORD_AUDIO_TYPE,
                WORD_AUDIO_ACCENT,
                WORD_AUDIO_VOICE,
                entry.lemma,
                str(storage_path),
                pair.duration_ms,
                WORD_AUDIO_PROVIDER,
                Jsonb(metadata),
            ),
        )


def import_day_audio(
    conn: psycopg.Connection,
    model: Model,
    audio_file: Path,
    output_root: Path,
    vocabulary_entries: list[VocabularyEntry],
    cursor: int,
) -> tuple[int, dict[str, object]]:
    day_number = day_number_from_name(audio_file)
    audio, sample_rate = decode_audio(audio_file)
    pairs = split_into_pairs(audio, sample_rate)

    day_result: dict[str, object] = {
        "file": audio_file.name,
        "day_number": day_number,
        "cursor_start": cursor + 1,
        "pair_count": len(pairs),
        "imported_count": 0,
        "strong_match_count": 0,
        "skipped_low_score_count": 0,
        "matches": [],
        "unmatched_pairs": [],
    }

    if not pairs:
        day_result["error"] = "No pair segments detected"
        return cursor, day_result

    vocabulary_slice = vocabulary_entries[cursor : cursor + LOOKAHEAD_WINDOW]
    grammar = build_day_grammar(vocabulary_slice)
    transcribe_pairs(pairs, grammar, model)
    alignments = align_pairs(pairs, vocabulary_slice)

    last_strong_cursor = cursor
    imported_count = 0
    skipped_low_score = 0
    strong_match_count = 0

    for alignment in alignments:
        pair = pairs[alignment.pair_index]
        if alignment.entry_index is None:
            day_result["unmatched_pairs"].append(
                {
                    "pair_index": pair.pair_index,
                    "transcript_raw": pair.raw_transcript,
                    "transcript_normalized": pair.normalized_transcript,
                    "reason": "no_alignment",
                }
            )
            continue

        entry = vocabulary_slice[alignment.entry_index]
        score = float(alignment.score or 0.0)
        match_item = {
            "pair_index": pair.pair_index,
            "entry_id": entry.entry_id,
            "lemma": entry.lemma,
            "score": round(score, 4),
            "transcript_raw": pair.raw_transcript,
            "transcript_normalized": pair.normalized_transcript,
            "duration_ms": pair.duration_ms,
        }

        if score >= MIN_STRONG_SCORE:
            strong_match_count += 1
            last_strong_cursor = max(last_strong_cursor, entry.index + 1)

        if score < MIN_IMPORT_SCORE:
            skipped_low_score += 1
            match_item["imported"] = False
            match_item["skip_reason"] = "low_score"
            day_result["matches"].append(match_item)
            continue

        output_path = export_pair_audio(output_root, entry.entry_id, pair)
        upsert_audio_asset(conn, entry, pair, output_path, day_number, audio_file.name, score)
        imported_count += 1
        match_item["imported"] = True
        match_item["storage_path"] = str(output_path)
        day_result["matches"].append(match_item)

    conn.commit()

    day_result["cursor_end"] = last_strong_cursor
    day_result["imported_count"] = imported_count
    day_result["strong_match_count"] = strong_match_count
    day_result["skipped_low_score_count"] = skipped_low_score
    return last_strong_cursor, day_result


def count_imported_assets(conn: psycopg.Connection) -> int:
    with conn.cursor() as cur:
        cur.execute(
            """
            SELECT COUNT(*)
            FROM vocabulary_audio_assets
            WHERE example_id IS NULL
              AND audio_type = %s
              AND provider = %s
            """,
            (WORD_AUDIO_TYPE, WORD_AUDIO_PROVIDER),
        )
        return int(cur.fetchone()[0])


def build_report_path(explicit_path: str) -> Path:
    if explicit_path.strip():
        return Path(explicit_path).resolve()
    timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
    return (DEFAULT_LOG_DIR / f"yinpin_import_report_{timestamp}.json").resolve()


def main() -> int:
    args = parse_args()
    source_dir = Path(args.source_dir).resolve()
    output_root = Path(args.output_root).resolve()
    model_dir = Path(args.model_dir).resolve()
    model_zip = Path(args.model_zip).resolve()
    env_file = Path(args.env_file).resolve()
    report_path = build_report_path(args.report_path)

    DEFAULT_LOG_DIR.mkdir(parents=True, exist_ok=True)
    output_root.mkdir(parents=True, exist_ok=True)
    ensure_vosk_model(model_dir, model_zip, args.model_url)

    if not source_dir.exists():
        raise RuntimeError(f"Audio source directory does not exist: {source_dir}")

    audio_files = list_audio_files(source_dir, args.start_day, args.end_day)
    if not audio_files:
        raise RuntimeError(f"No matching mp3 files found in {source_dir}")

    settings = load_settings(env_file)
    SetLogLevel(-1)

    log(f"Using source directory: {source_dir}")
    log(f"Using output root: {output_root}")
    log(f"Using Vosk model: {model_dir}")
    log(f"Processing files: {len(audio_files)}")

    report: dict[str, object] = {
        "started_at": datetime.now().isoformat(timespec="seconds"),
        "source_dir": str(source_dir),
        "output_root": str(output_root),
        "model_dir": str(model_dir),
        "files": [],
    }

    with connect_db(settings) as conn:
        entries = load_vocabulary_entries(conn)
        report["vocabulary_entry_count"] = len(entries)
        report["existing_imported_assets_before"] = count_imported_assets(conn)

        model = Model(str(model_dir))
        cursor = 0
        total_imported = 0

        for audio_file in audio_files:
            log(f"Processing {audio_file.name} from cursor {cursor + 1}")
            try:
                cursor, day_result = import_day_audio(conn, model, audio_file, output_root, entries, cursor)
            except Exception as exc:  # noqa: BLE001
                conn.rollback()
                day_result = {
                    "file": audio_file.name,
                    "day_number": day_number_from_name(audio_file),
                    "cursor_start": cursor + 1,
                    "error": str(exc),
                }
                log(f"Failed {audio_file.name}: {exc}")
            else:
                total_imported += int(day_result.get("imported_count", 0))
                log(
                    f"Imported {day_result.get('imported_count', 0)} clips, "
                    f"strong matches {day_result.get('strong_match_count', 0)}, "
                    f"next cursor {day_result.get('cursor_end', cursor)}"
                )

            cast_files = report["files"]
            assert isinstance(cast_files, list)
            cast_files.append(day_result)

        report["existing_imported_assets_after"] = count_imported_assets(conn)
        report["final_cursor"] = cursor
        report["total_imported"] = total_imported

    report["finished_at"] = datetime.now().isoformat(timespec="seconds")
    report_path.parent.mkdir(parents=True, exist_ok=True)
    report_path.write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8")
    log(f"Report written: {report_path}")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as exc:  # noqa: BLE001
        print(f"Import failed: {exc}", file=sys.stderr, flush=True)
        raise SystemExit(1)
