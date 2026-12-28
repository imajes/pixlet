"""Regenerate decoded reference masks with an externally built Pixlet v0.56.0 and dwebp.

Use 'python3 -B regenerate.py /path/to/pixlet /path/to/fido-six-127.star > new.json'.
Writes only to a temporary directory and standard output. Compare before replacing test data.
"""
from hashlib import sha256
import json
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory

STANDALONE_SHA = "6043e6ecbbbec17f85f113dfbff5fd3b014518050a55e273497e6393f09fabd6"
MESSAGES = {
    "ordinary": "Go home at six.",
    "context": "rerun before",
    "tight": "FqFqFqFqFqFqFqFq",
    "descenders": "A good dog jumps quietly by my rug.",
    "story": "The river was high. A dog on the bridge dropped its ball in the water. We ran down the bank. The dog was there first.",
}


def read_page(path):
    pam = subprocess.check_output(["dwebp", path, "-quiet", "-pam", "-o", "-"])
    header, _, pixels = pam.partition(b"ENDHDR\n")
    required = {b"WIDTH 64", b"HEIGHT 32", b"DEPTH 4", b"MAXVAL 255"}
    if len(pixels) != 8192 or not required.issubset(header.splitlines()):
        raise ValueError(f"Expected a 64 by 32 RGBA still image in {path}")
    palette = {bytes((v, v, v, 255)): mark for v, mark in zip((0, 85, 170, 255), ".123")}
    cells = "".join(palette[pixels[i:i + 4]] for i in range(0, len(pixels), 4))
    rows = [cells[i:i + 64].rstrip(".") for i in range(0, len(cells), 64)]
    top = next(y for y, row in enumerate(rows) if row)
    bottom = max(y for y, row in enumerate(rows) if row)
    return {"top": top, "rows": rows[top:bottom + 1]}


def generate(binary, standalone, tmp):
    if sha256(standalone.read_bytes()).hexdigest() != STANDALONE_SHA:
        raise ValueError("Expected the released Fido Six #127 Pixlet app")
    # Isolate the app from any neighboring modules or cached bytecode.
    app = tmp / "reference.star"
    app.write_bytes(standalone.read_bytes())
    for name, text in MESSAGES.items():
        pages = []
        for page in range(1, 16):
            path = tmp / f"{name}-{page}.webp"
            result = subprocess.run(
                [binary, "render", "-o", path, app, f"message={text}", f"screen={page}"],
                cwd=tmp, capture_output=True, timeout=30, text=True,
            )
            if result.returncode:
                last = f"Choose a screen from 1 to {page - 1}."
                if pages and result.stderr.strip().endswith(last) and not path.exists():
                    break
                raise RuntimeError(result.stderr)
            pages.append(read_page(path))
        else:
            raise ValueError("Unexpectedly many reference pages")
        yield {"name": name, "text": text, "pages": pages}


if __name__ == "__main__":
    pixlet, source = (Path(s).resolve(strict=True) for s in sys.argv[1:])
    with TemporaryDirectory() as directory:
        print(json.dumps(list(generate(pixlet, source, Path(directory))), indent=2))
