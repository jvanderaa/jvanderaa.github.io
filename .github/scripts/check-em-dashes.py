"""Fail when a change adds an em-dash (U+2014) to post or page prose.

Usage: python3 .github/scripts/check-em-dashes.py [base-ref [head-ref]]

Checks only lines added between the merge base with base-ref (default
origin/main) and head-ref (default HEAD), so older posts are not rewritten.
Fix a failure with a period, colon, comma, or parentheses (WRITING_STYLE.md,
section 4). Exempt: the "— Josh" sign-off line and HTML comments.
"""
import re
import subprocess
import sys

DASH = '\u2014'
base = sys.argv[1] if len(sys.argv) > 1 else 'origin/main'
head = sys.argv[2] if len(sys.argv) > 2 else 'HEAD'


def git(*args):
    return subprocess.run(['git', *args], check=True, capture_output=True, text=True).stdout


merge_base = git('merge-base', base, head).strip()
diff = git("diff", "-U0", "--no-color", merge_base, head, "--", ":(glob)content/**/*.md", ":(glob)content/**/*.markdown")

problems = []
path = None
line_no = 0
for line in diff.splitlines():
    if line.startswith('+++ '):
        path = line[6:]
    elif line.startswith('@@'):
        line_no = int(re.search(r'\+(\d+)', line).group(1)) - 1
    elif line.startswith('+') and not line.startswith('+++'):
        line_no += 1
        text = line[1:]
        if DASH not in text:
            continue
        if re.match(r'\s*' + DASH + r' Josh\s*$', text) or text.lstrip().startswith('<!--'):
            continue
        problems.append(f'  {path}:{line_no}: {text.strip()[:100]}')

if problems:
    print('Added em-dash (U+2014); use a period, colon, comma, or parentheses instead (WRITING_STYLE.md section 4):', file=sys.stderr)
    print('\n'.join(problems), file=sys.stderr)
    raise SystemExit(1)
print('No em-dashes added to content.')
