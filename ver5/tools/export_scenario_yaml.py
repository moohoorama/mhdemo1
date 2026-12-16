#!/usr/bin/env python3
"""Export scenario event dialogues and narrations to per-chapter YAML files.

Includes:
  - story*.json: say / narrate nodes (in order)
  - stage*.json referenced by battle nodes: Events -> Do -> say / cutscene say

Excludes:
  - explore*.json NPC dialogues
"""

from __future__ import annotations

import json
import os
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SCENARIO_DIR = ROOT / "ver5" / "assets" / "scenario" / "hero"
DATA_DIR = ROOT / "ver5" / "assets" / "data"
OUT_DIR = ROOT / "result" / "scenario"


def load_name_map() -> dict[str, str]:
    names: dict[str, str] = {}
    for fname in ("characters.json", "characters_story.json"):
        p = DATA_DIR / fname
        if not p.exists():
            continue
        with p.open(encoding="utf-8") as f:
            data = json.load(f)
        chars = data.get("Characters", data) if isinstance(data, dict) else {}
        for cid, info in chars.items():
            if isinstance(info, dict) and info.get("Name"):
                names[cid] = info["Name"]
    return names


def stage_file_for_id(stage_id: str) -> Path | None:
    """Map stage ID like 'B01', 'B25v', 'B27r' to 'stage01.json', 'stage25v.json', etc."""
    sid = stage_id.strip()
    if sid.startswith(("B", "b")):
        sid = sid[1:]
    candidate = SCENARIO_DIR / f"stage{sid}.json"
    if candidate.exists():
        return candidate
    candidate_lower = SCENARIO_DIR / f"stage{sid.lower()}.json"
    if candidate_lower.exists():
        return candidate_lower
    return None


def resolve_speaker(
    speaker_id: str,
    name_map: dict[str, str],
    stage_names: dict[str, str],
    missing: set[str],
) -> str:
    if not speaker_id:
        return "나레이션"
    if speaker_id in stage_names:
        return stage_names[speaker_id]
    if speaker_id in name_map:
        return name_map[speaker_id]
    if "·" in speaker_id:
        parts = [resolve_speaker(p.strip(), name_map, stage_names, missing) for p in speaker_id.split("·")]
        return "·".join(parts)
    # Handle composite or suffix ids like "scout_1" if base exists
    base = speaker_id.split("_")[0]
    if base in name_map:
        return name_map[base]
    missing.add(speaker_id)
    return speaker_id


def extract_stage_entries(
    stage_path: Path,
    name_map: dict[str, str],
    missing: set[str],
) -> list[tuple[str, str]]:
    with stage_path.open(encoding="utf-8") as f:
        data = json.load(f)

    # Collect unit/group-level custom names or Character refs from Spawns/Units
    stage_names: dict[str, str] = {}
    for key in ("Spawns", "Units", "Allies", "Enemies", "Neutrals"):
        for u in data.get(key, []) or []:
            if not isinstance(u, dict):
                continue
            resolved = u.get("Name") or name_map.get(u.get("Character", ""), "")
            if not resolved:
                continue
            for ref_key in ("ID", "Group"):
                ref = u.get(ref_key)
                if ref and ref not in stage_names:
                    stage_names[ref] = resolved

    entries: list[tuple[str, str]] = []
    for ev in data.get("Events", []) or []:
        for act in ev.get("Do", []) or []:
            kind = act.get("Kind")
            if kind == "say":
                for line in act.get("Lines", []) or []:
                    text = (line.get("Text") or "").strip()
                    if not text:
                        continue
                    actor = line.get("Actor") or line.get("Unit") or line.get("Speaker") or ""
                    speaker = resolve_speaker(actor, name_map, stage_names, missing)
                    entries.append((speaker, text))
                # Fallback if single-line say
                if not act.get("Lines") and act.get("Text"):
                    text = act["Text"].strip()
                    actor = act.get("Actor") or act.get("Unit") or act.get("Speaker") or ""
                    speaker = resolve_speaker(actor, name_map, stage_names, missing)
                    entries.append((speaker, text))
            elif kind == "cutscene":
                for step_grp in act.get("Steps", []) or []:
                    steps = step_grp if isinstance(step_grp, list) else [step_grp]
                    for st in steps:
                        if not isinstance(st, dict):
                            continue
                        if st.get("Kind") == "say":
                            text = (st.get("Text") or "").strip()
                            if not text:
                                continue
                            actor = st.get("Unit") or st.get("Actor") or st.get("Speaker") or ""
                            speaker = resolve_speaker(actor, name_map, stage_names, missing)
                            entries.append((speaker, text))
                        elif st.get("Kind") == "narrate":
                            text = (st.get("Text") or "").strip()
                            if text:
                                entries.append(("나레이션", text))
            elif kind == "narrate":
                text = (act.get("Text") or "").strip()
                if text:
                    entries.append(("나레이션", text))
    return entries


def extract_story_node_list(
    nodes: list[dict],
    name_map: dict[str, str],
    missing_speakers: set[str],
) -> list[tuple[str, str]]:
    out: list[tuple[str, str]] = []
    for node in nodes or []:
        kind = node.get("Kind")
        if kind == "narrate":
            text = (node.get("Text") or "").strip()
            if text:
                out.append(("나레이션", text))
        elif kind == "say":
            text = (node.get("Text") or "").strip()
            if text:
                speaker_id = node.get("Speaker") or ""
                speaker = resolve_speaker(speaker_id, name_map, {}, missing_speakers)
                out.append((speaker, text))
    return out


def yaml_quote(s: str) -> str:
    return json.dumps(s, ensure_ascii=False)


def main() -> int:
    name_map = load_name_map()
    OUT_DIR.mkdir(parents=True, exist_ok=True)

    with (SCENARIO_DIR / "scenario.json").open(encoding="utf-8") as f:
        scenario = json.load(f)

    missing_speakers: set[str] = set()
    missing_stages: list[str] = []
    total_lines = 0
    written_files = 0

    for ch in scenario.get("Chapters", []):
        ch_id = ch["ID"]
        story_file = SCENARIO_DIR / ch["File"]
        if not story_file.exists():
            print(f"[WARN] missing story file: {story_file}", file=sys.stderr)
            continue

        with story_file.open(encoding="utf-8") as f:
            story = json.load(f)

        entries: list[tuple[str, str]] = []
        seen_stages: set[str] = set()
        events_inserted = False
        story_events = story.get("Events", []) or []

        for node in story.get("Nodes", []) or []:
            kind = node.get("Kind")
            if kind == "narrate":
                text = (node.get("Text") or "").strip()
                if text:
                    entries.append(("나레이션", text))
            elif kind == "say":
                text = (node.get("Text") or "").strip()
                if text:
                    speaker_id = node.get("Speaker") or ""
                    speaker = resolve_speaker(speaker_id, name_map, {}, missing_speakers)
                    entries.append((speaker, text))
            elif kind == "explore":
                if story_events and not events_inserted:
                    entries.extend(extract_story_node_list(story_events, name_map, missing_speakers))
                    events_inserted = True
            elif kind == "battle":
                stage_id = node.get("Stage") or ""
                if stage_id and stage_id not in seen_stages:
                    seen_stages.add(stage_id)
                    stage_path = stage_file_for_id(stage_id)
                    if stage_path is None:
                        missing_stages.append(f"{ch_id}:{stage_id}")
                    else:
                        entries.extend(extract_stage_entries(stage_path, name_map, missing_speakers))

        if story_events and not events_inserted:
            entries.extend(extract_story_node_list(story_events, name_map, missing_speakers))

        out_path = OUT_DIR / f"chapter_{ch_id}.yaml"
        lines = [f"- {speaker}: {yaml_quote(text)}\n" for speaker, text in entries]
        with out_path.open("w", encoding="utf-8") as f:
            f.writelines(lines)

        written_files += 1
        total_lines += len(entries)

    print(f"Exported {written_files} chapter YAML files ({total_lines} lines) to {OUT_DIR}")
    if missing_stages:
        print("Missing stage files:", missing_stages, file=sys.stderr)
    if missing_speakers:
        print("Unmapped speaker IDs:", sorted(missing_speakers), file=sys.stderr)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
