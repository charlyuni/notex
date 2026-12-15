#!/usr/bin/env python3
"""Render a PRESENTADOR/EXPERTO podcast script with macOS built-in voices."""

from __future__ import annotations

import argparse
import re
import shutil
import subprocess
import tempfile
from pathlib import Path


VOICE_BY_SPEAKER = {
    "PRESENTADOR": "Mónica",
    "EXPERTO": "Reed",
}


def parse_script(path: Path) -> list[tuple[str, str]]:
    segments: list[tuple[str, str]] = []
    for raw_line in path.read_text(encoding="utf-8").splitlines():
        line = raw_line.strip()
        match = re.match(r"^(PRESENTADOR|EXPERTO):\s*(.+)$", line)
        if match:
            segments.append((match.group(1), match.group(2)))
    if not segments:
        raise ValueError(f"No se encontraron líneas PRESENTADOR/EXPERTO en {path}")
    return segments


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("script", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()

    if shutil.which("say") is None or shutil.which("ffmpeg") is None:
        raise SystemExit("Se necesitan los comandos macOS 'say' y 'ffmpeg'.")

    segments = parse_script(args.script)
    args.output.parent.mkdir(parents=True, exist_ok=True)

    with tempfile.TemporaryDirectory(prefix="notex-podcast-") as temp_dir:
        temp_path = Path(temp_dir)
        audio_files: list[Path] = []
        for index, (speaker, text) in enumerate(segments):
            audio_path = temp_path / f"segment-{index:04d}.aiff"
            subprocess.run(
                ["say", "-v", VOICE_BY_SPEAKER[speaker], "-r", "166", "-o", str(audio_path), text],
                check=True,
            )
            audio_files.append(audio_path)

        concat_path = temp_path / "concat.txt"
        concat_path.write_text(
            "".join(f"file '{audio_file.as_posix()}'\n" for audio_file in audio_files),
            encoding="utf-8",
        )
        subprocess.run(
            [
                "ffmpeg",
                "-y",
                "-f",
                "concat",
                "-safe",
                "0",
                "-i",
                str(concat_path),
                "-c:a",
                "aac",
                "-b:a",
                "128k",
                str(args.output),
            ],
            check=True,
        )

    print(f"Audio generado: {args.output}")


if __name__ == "__main__":
    main()
