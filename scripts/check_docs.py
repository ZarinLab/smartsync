"""Check project guide links without fetching remote content."""
from pathlib import Path
import re
import sys

root = Path(__file__).resolve().parents[1]
pages = [*root.glob("*.md"), *(root / "docs").rglob("*.md")]
broken = []
for page in pages:
    prose = re.sub(r"^```.*?^``` *$", "", page.read_text(), flags=re.M | re.S)
    for link in re.findall(r"\]\(([^)]+)\)", prose):
        if link.startswith(("http://", "https://", "mailto:")):
            continue
        path, _, anchor = link.partition("#")
        target = (page.parent / path).resolve() if path else page
        if not target.is_relative_to(root) or not target.is_file():
            broken.append(f"{page.name}: {link}")
        elif anchor:
            titles = re.findall(r"^#{1,6} +(.+)$", target.read_text(), re.M)
            if anchor not in {re.sub(r"[^\w -]", "", t.lower()).replace(" ", "-") for t in titles}:
                broken.append(f"{page.name}: {link}")
if broken:
    sys.exit("\n".join(broken))
