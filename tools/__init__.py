"""GoFixMsg verification tooling package.

Tools are run as standalone scripts (``python3 tools/<subdir>/<script>.py``),
not imported as a package. Each tool locates the repository root via
:func:`find_repo_root` instead of hardcoded ``os.path.dirname`` chains.
"""

from pathlib import Path

_MARKERS = ("AGENTS.md", "docs/okf/index.md")


def find_repo_root(start: Path | None = None) -> Path:
    """Walk up from *start* until a marker file is found."""
    if start is None:
        start = Path(__file__).resolve().parent
    cur = start.resolve()
    for _ in range(10):
        if any((cur / m).exists() for m in _MARKERS):
            return cur
        if cur.parent == cur:
            break
        cur = cur.parent
    return cur
