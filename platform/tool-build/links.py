from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import urljoin, urlparse

root = Path("apps/docs/dist")
errors = []

class Links(HTMLParser):
    def handle_starttag(self, tag, attrs):
        if tag == "link" and dict(attrs).get("rel") == "canonical":
            return
        for key, value in attrs:
            if key not in ("src", "href") or not value:
                continue
            target = urlparse(urljoin(base, value))
            if target.netloc != "mxshdev.github.io":
                continue
            file = root / target.path.removeprefix("/minipick/")
            if not target.path.startswith("/minipick/") or not (file.is_file() or (file/"index.html").is_file()):
                errors.append((str(page), value))

pages = list(root.rglob("*.html"))
assert len(pages) >= 12
for page in pages:
    base = "https://mxshdev.github.io/minipick/" + page.relative_to(root).as_posix()
    Links().feed(page.read_text())
if errors:
    raise SystemExit(str(errors[:10]))
print(f"Verified internal links on {len(pages)} pages")
