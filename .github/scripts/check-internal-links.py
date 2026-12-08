"""Fail when a built page links to a josh-v.com path that does not exist.

Usage: python3 .github/scripts/check-internal-links.py [public-dir]

Run after `hugo --gc --minify`. A target counts as present when it is a built
file, a built directory with index.html, or matched by a rule in static/_redirects.
Fix a failure by pointing the link at the current URL (the post slug), or add a
redirect to static/_redirects when the old URL must keep working.
"""
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import unquote, urljoin, urlsplit
import re
import sys

SITE_HOSTS = {'josh-v.com', 'www.josh-v.com', 'jvanderaa.github.io'}
public = Path(sys.argv[1] if len(sys.argv) > 1 else 'public')


def redirect_sources():
    path = Path('static/_redirects')
    if not path.exists():
        return []
    sources = []
    for line in path.read_text().splitlines():
        parts = line.split()
        if parts and not parts[0].startswith('#'):
            sources.append(parts[0])
    return sources


REDIRECTS = redirect_sources()


def redirected(url_path):
    for source in REDIRECTS:
        if source.endswith('*') and url_path.startswith(source[:-1]):
            return True
        if url_path.rstrip('/') == source.rstrip('/'):
            return True
    return False


class Links(HTMLParser):
    def __init__(self):
        super().__init__()
        self.found = []

    def handle_starttag(self, tag, attrs):
        for name, value in attrs:
            if name in ('href', 'src') and value:
                self.found.append(value)


broken = {}
pages = [p for p in public.rglob('*.html')]
for page in pages:
    parser = Links()
    parser.feed(page.read_text(errors='ignore'))
    page_url = '/' + page.relative_to(public).parent.as_posix() + '/'
    for raw in parser.found:
        parts = urlsplit(raw)
        if parts.scheme not in ('', 'http', 'https'):
            continue
        if parts.netloc and parts.netloc not in SITE_HOSTS:
            continue
        if not parts.path:
            continue
        url_path = unquote(urljoin(page_url, parts.path))
        target = public / url_path.lstrip('/')
        if target.is_file() or (target / 'index.html').is_file() or redirected(url_path):
            continue
        broken.setdefault(url_path, set()).add(page.relative_to(public).as_posix())

if broken:
    print('Broken internal links (point at the current URL or add a redirect to static/_redirects):', file=sys.stderr)
    for url_path, sources in sorted(broken.items()):
        print(f'  {url_path}  <-  {sorted(sources)[0]}' + (f' (+{len(sources) - 1} more)' if len(sources) > 1 else ''), file=sys.stderr)
    raise SystemExit(1)
print(f'Internal links resolve across {len(pages)} built pages.')
