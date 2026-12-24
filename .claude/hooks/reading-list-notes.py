#!/usr/bin/env python3
"""PreToolUse hook of the cloud sessions for the Agent tool: notes ride a task's reading list.

When a subagent's prompt names an existing reading list (a file ending in "reading.md", which an explorer writes:
.claude/rules/cloud-sessions.md), this hook appends to that list every note whose `paths` match a file the list or the
prompt names, once per note. The notes are the .md files of .claude/notes/ and of ~/.meurpg-notes/ (written by the
environment's setup script). A note's front matter holds only its `paths:` list of globs, where `*` also matches `/`.

The hook runs on the lead agent's own call, before the helper starts, so a note reaches the helper that reads its list
whatever tool it later edits with. Each list it changes gets a line in ~/knowledge-notes.log (time, agent type, list,
notes). It never blocks a call: it prints nothing, and any error ends it with exit 0."""
import fnmatch
import glob
import json
import os
import re
import sys
import time

LIST_RE = re.compile(r"[~/][\w./~-]*reading\.md")
PATH_RE = re.compile(r"[\w.~-]+(?:/[\w.*-]+)+")
HEADING = "## Notes for these files"
INTRO = "The session's Agent hook adds these notes for the files above. They are part of this list."


def note_dirs():
    project = os.environ.get("CLAUDE_PROJECT_DIR") or os.getcwd()
    return [os.path.join(project, ".claude", "notes"), os.path.expanduser("~/.meurpg-notes")]


def read_note(path):
    """(globs, body) of a note file, or None when it has no front matter."""
    with open(path, encoding="utf-8") as f:
        text = f.read()
    if not text.startswith("---\n"):
        return None
    end = text.find("\n---\n", 4)
    if end < 0:
        return None
    globs = [g.strip().strip("\"'") for g in re.findall(r"^\s+-\s+(.+)$", text[4:end], re.M)]
    return globs, text[end + 5:].strip()


def load_notes():
    notes = []
    for folder in note_dirs():
        for path in sorted(glob.glob(os.path.join(folder, "*.md"))):
            note = read_note(path)
            if note and note[0]:
                notes.append((os.path.splitext(os.path.basename(path))[0], note[0], note[1]))
    return notes


def named_paths(text):
    """Every path-like token of a text with each of its tails, so /home/u/meuRPG/a/b.go also gives a/b.go."""
    out = set()
    for token in PATH_RE.findall(text):
        parts = [p for p in token.split("/") if p not in ("", ".")]
        for i in range(len(parts)):
            out.add("/".join(parts[i:]))
    return out


def add_notes(reading_list, prompt, notes):
    """Appends the matching notes the list lacks; returns their names."""
    with open(reading_list, encoding="utf-8") as f:
        text = f.read()
    paths = named_paths(text.split(HEADING)[0] + "\n" + prompt)
    new = [(name, body) for name, globs, body in notes
           if f"<!-- note: {name} -->" not in text
           and any(fnmatch.fnmatchcase(p, g) for g in globs for p in paths)]
    if not new:
        return []
    lines = [] if HEADING in text else ["", HEADING, "", INTRO, ""]
    for name, body in new:
        lines += [f"<!-- note: {name} -->", body, ""]
    with open(reading_list, "a", encoding="utf-8") as f:
        f.write(("" if text.endswith("\n") else "\n") + "\n".join(lines))
    return [name for name, _ in new]


def main():
    try:
        event = json.load(sys.stdin)
        tool_input = event.get("tool_input")
        if not isinstance(tool_input, dict):
            return
        prompt = str(tool_input.get("prompt") or "")
        lists = [os.path.expanduser(p) for p in dict.fromkeys(LIST_RE.findall(prompt))]
        lists = [p for p in lists if os.path.isfile(p)]
        if not lists:
            return
        notes = load_notes()
        if not notes:
            return
        for reading_list in lists:
            added = add_notes(reading_list, prompt, notes)
            if added:
                with open(os.path.expanduser("~/knowledge-notes.log"), "a", encoding="utf-8") as log:
                    stamp = time.strftime("%Y-%m-%dT%H:%M:%S")
                    kind = tool_input.get("subagent_type") or "-"
                    log.write(f"{stamp} {kind} {reading_list} {','.join(added)}\n")
    except Exception:  # a note never stops the session
        return


if __name__ == "__main__":
    main()
    sys.exit(0)
