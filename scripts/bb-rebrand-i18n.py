#!/usr/bin/env python3
"""bb-mattermost-fork: rebrand visible 'Mattermost' references in en.json.

Idempotent — running it twice is a no-op (replacements are stable).
Preserves:
  - 'Mattermost, Inc.' (legal copyright attribution)
  - 'Mattermost Mobile/Desktop/Boards/Playbooks/Cloud' (their product names we still use)
  - URLs (mattermost.com, github.com/mattermost/...)
  - The explicit credit / fork-source notice (added separately)

Run:
  py webapp/channels/src/i18n/en.json  # via this script:
  py scripts/bb-rebrand-i18n.py
"""
import json
import re
import sys
from pathlib import Path

REPO = Path(__file__).resolve().parents[1]
EN_JSON = REPO / "webapp" / "channels" / "src" / "i18n" / "en.json"

PRODUCT = "BinaryBeach.io Chat"
COMPANY = "Binary Beach LLC"

# Phrase replacements applied in order. Each is (pattern, replacement) where
# pattern is a compiled regex with word boundaries. Order matters — more
# specific patterns must come first so generic ones don't catch them.
RULES = [
    # Preserve specific copyright / company / product / URL strings by
    # NOT touching them — handled implicitly because the phrase patterns
    # below don't match them.

    # The about-modal copyright — keep upstream attribution AND add ours.
    (
        r"Copyright 2015 - \{currentYear\} Mattermost, Inc\. All rights reserved",
        f"Mattermost source © 2015-{{currentYear}} Mattermost, Inc. — Fork modifications © {{currentYear}} {COMPANY}. All rights reserved.",
    ),

    # Common conversational phrases — replace product mention with PRODUCT.
    (r"\bWelcome to Mattermost\b", f"Welcome to {PRODUCT}"),
    (r"\bMattermost is\b", f"{PRODUCT} is"),
    (r"\bMattermost will\b", f"{PRODUCT} will"),
    (r"\bMattermost was\b", f"{PRODUCT} was"),
    (r"\bMattermost has\b", f"{PRODUCT} has"),
    (r"\bMattermost can\b", f"{PRODUCT} can"),
    (r"\bMattermost cannot\b", f"{PRODUCT} cannot"),
    (r"\bMattermost won't\b", f"{PRODUCT} won't"),
    (r"\bMattermost server\b", f"{PRODUCT} server"),
    (r"\bMattermost workspace\b", f"{PRODUCT} workspace"),
    (r"\bMattermost team\b", f"{PRODUCT} team"),
    (r"\bMattermost account\b", f"{PRODUCT} account"),
    (r"\bMattermost session\b", f"{PRODUCT} session"),
    (r"\bMattermost on (web|your)", lambda m: f"{PRODUCT} on " + m.group(1)),
    (r"\byour Mattermost\b", f"your {PRODUCT}"),
    (r"\bto Mattermost\b", f"to {PRODUCT}"),
    (r"\bin Mattermost\b", f"in {PRODUCT}"),
    (r"\busing Mattermost\b", f"using {PRODUCT}"),
    (r"\buse Mattermost\b", f"use {PRODUCT}"),
    (r"\bopen Mattermost\b", f"open {PRODUCT}"),
    (r"\baccess Mattermost\b", f"access {PRODUCT}"),
    (r"\babout Mattermost\b", f"about {PRODUCT}"),
    (r"\bwith Mattermost\b", f"with {PRODUCT}"),
    (r"\bfor Mattermost\b", f"for {PRODUCT}"),
    (r"\bvia Mattermost\b", f"via {PRODUCT}"),
    (r"\bMattermost notifications\b", f"{PRODUCT} notifications"),
    (r"\bMattermost username\b", f"{PRODUCT} username"),
    (r"\bMattermost password\b", f"{PRODUCT} password"),
    (r"\bMattermost user\b", f"{PRODUCT} user"),
    (r"\bMattermost users\b", f"{PRODUCT} users"),
    (r"\bMattermost admin\b", f"{PRODUCT} admin"),
    (r"\bMattermost system\b", f"{PRODUCT} system"),
    (r"\bMattermost installation\b", f"{PRODUCT} installation"),
    (r"\bMattermost installations\b", f"{PRODUCT} installations"),
    (r"\bMattermost chat interface\b", f"{PRODUCT} interface"),
    (r"\bMattermost interface\b", f"{PRODUCT} interface"),
    (r"\bMattermost web client\b", f"{PRODUCT} web client"),
    (r"\bMattermost API\b", f"{PRODUCT} API"),
    (r"\bMattermost (public |direct )?channels\b", lambda m: f"{PRODUCT} " + (m.group(1) or "") + "channels"),
    (r"\bfrom Mattermost\b", f"from {PRODUCT}"),
    (r"\baway from Mattermost\b", f"away from {PRODUCT}"),
    (r"\bMattermost contains\b", f"{PRODUCT} contains"),
    (r"\bMattermost performs\b", f"{PRODUCT} performs"),
    (r"\bMattermost attempts\b", f"{PRODUCT} attempts"),
    (r"\bMattermost synchronizes\b", f"{PRODUCT} synchronizes"),
    (r"\bMattermost to bind\b", f"{PRODUCT} to bind"),
    (r"\bMattermost to load\b", f"{PRODUCT} to load"),
    (r"\bMattermost System Console\b", f"{PRODUCT} System Console"),
    (r"\bAt Mattermost\b", f"At {COMPANY}"),
    (r"<b>Mattermost</b>", f"<b>{PRODUCT}</b>"),

    # NOT replaced (preserved): 'Mattermost, Inc.', 'Mattermost Mobile',
    # 'Mattermost Desktop', 'Mattermost Boards', 'Mattermost Playbooks',
    # 'Mattermost Cloud', 'Mattermost Calls', 'Mattermost AI',
    # 'Mattermost Hosted Push Notification Service' (their hosted service),
    # 'Mattermost Software Evaluation Agreement' (their legal doc),
    # 'Mattermost Community' (upstream community link).
]


def main() -> int:
    if not EN_JSON.exists():
        print(f"ERROR: {EN_JSON} not found", file=sys.stderr)
        return 1
    data = json.loads(EN_JSON.read_text(encoding="utf-8"))
    if not isinstance(data, dict):
        print("ERROR: en.json is not a flat key-value object", file=sys.stderr)
        return 1

    counts = {}
    new_data = {}
    for key, value in data.items():
        if not isinstance(value, str):
            new_data[key] = value
            continue
        new = value
        for pattern, replacement in RULES:
            if callable(replacement):
                new2 = re.sub(pattern, replacement, new)
            else:
                new2 = re.sub(pattern, replacement, new)
            if new2 != new:
                counts[pattern] = counts.get(pattern, 0) + 1
                new = new2
        new_data[key] = new

    EN_JSON.write_text(
        json.dumps(new_data, indent=2, ensure_ascii=False) + "\n",
        encoding="utf-8",
    )

    total = sum(counts.values())
    print(f"Replaced {total} string(s) across {len(counts)} pattern(s):")
    for pattern, n in sorted(counts.items(), key=lambda kv: -kv[1]):
        print(f"  {n:4d}  {pattern}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
