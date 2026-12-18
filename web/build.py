# /// script
# dependencies = ["markdown", "pygments"]
# ///
"""Builds ../index.html and ../prerequisites.html from the Markdown files.  Run: uv run web/build.py"""
import base64
import html
import re
from pathlib import Path

import markdown
from pygments import highlight
from pygments.formatters import HtmlFormatter
from pygments.lexers import get_lexer_by_name

WEB = Path(__file__).parent
ROOT = WEB.parent
NAMES = {"python": "Python", "go": "Go", "bash": "Terminal", "json": "JSON", "text": "Memory"}
# Output file -> (Persian source, English source)
PAGES = {
    "index.html": ("Readme_fa.md", "Readme.md"),
    "prerequisites.html": ("Prerequisites_fa.md", "Prerequisites.md"),
}
COPY = {"fa": "کپی", "en": "Copy"}


def code_block(lang, code, ui):
    title = NAMES[lang]
    # Go snippets start with "// views.go": show that as the block's title instead.
    if m := re.match(r"// (\w+\.go)\n+", code):
        title, code = m[1], code[m.end():]
    body = highlight(code, get_lexer_by_name(lang), HtmlFormatter(nowrap=True))
    return (
        f'<figure class="code {lang}" dir="ltr"><figcaption><span>{title}</span>'
        f'<button type="button" class="copy">{COPY[ui]}</button></figcaption>'
        f'<pre tabindex="0"><code>{body}</code></pre></figure>'
    )


def slug(text):
    return re.sub(r"[^\w\- \u200c]", "", text.lower().strip()).replace(" ", "-")


def render(name, ui):
    text = (ROOT / name).read_text()
    text = re.sub(r'^(<div dir="rtl">|</div>)$', "", text, flags=re.M)
    blocks = []

    def stash(m):
        blocks.append(code_block(m[1], m[2], ui))
        return f"\n\nCODEBLOCK{len(blocks) - 1}X\n\n"

    text = re.sub(r"^```(\w+)\n(.*?)^```$", stash, text, flags=re.S | re.M)

    title = re.search(r"^# (.+)$", text, re.M)[1]
    # Between the title and the first "## " sit the language links and the intro.
    intro, rest = text.split("\n## ", 1)
    intro = intro.split("\n", 1)[1] if intro.startswith("#") else intro.split(title, 1)[1]
    intro = re.sub(r"^.*((Readme|Prerequisites)(_fa)?\.md|index\.html).*$", "", intro, flags=re.M)
    rest = "## " + rest.split("\n## ", 1)[1]  # drop the table of contents

    md = lambda s: markdown.markdown(s, extensions=["tables"])
    body = md(rest)

    ids, toc = {}, []

    def heading(m):
        level, inner = int(m[1]), m[2]
        plain = html.unescape(re.sub(r"<.*?>", "", inner))
        anchor = f"{ui}-{len(toc) + 1}"  # same number in both languages
        ids[slug(plain)] = anchor
        toc.append((level, anchor, inner))
        return f'<h{level} id="{anchor}">{inner}</h{level}>'

    body = re.sub(r"<h([23])>(.*?)</h\1>", heading, body)
    body = re.sub(r"<p><strong>(Django|DRF|Python)</strong></p>", r'<p class="side dj">\1</p>', body)
    body = re.sub(r"<p><strong>(Gin.*?|Go)</strong></p>", r'<p class="side go">\1</p>', body)
    body = body.replace("<table>", '<div class="table"><table>').replace("</table>", "</table></div>")
    body = re.sub(r"<p>CODEBLOCK(\d+)X</p>", lambda m: blocks[int(m[1])], body)
    assert "CODEBLOCK" not in body

    nav = "".join(f'<a class="l{lv}" href="#{a}">{t}</a>' for lv, a, t in toc)
    return {"title": title, "intro": md(intro), "body": body, "nav": nav, "ids": ids, "count": len(toc)}


def resolve_links(doc, name, docs):
    """Turns links between Markdown files into links between HTML pages."""
    output = {src: out for out, sources in PAGES.items() for src in sources}

    def link(m):
        target, anchor = m[1] or name, html.unescape(m[2] or "")
        if target not in output:
            return m[0]
        ui = "fa" if "_fa" in target else "en"
        page = "" if target == name else output[target]
        return f'href="{page}#{docs[target]["ids"][anchor] if anchor else ui}"'

    for key in ("intro", "body"):
        doc[key] = re.sub(r'href="([\w.]*)(?:#(.*?))?"', link, doc[key])


def main():
    docs = {src: render(src, ui) for pair in PAGES.values() for src, ui in zip(pair, ("fa", "en"))}
    for name, doc in docs.items():
        resolve_links(doc, name, docs)
    template = (WEB / "template.html").read_text()
    for weight in ("Regular", "Bold"):
        font = base64.b64encode((WEB / f"Vazirmatn-{weight}.woff2").read_bytes()).decode()
        template = template.replace(f"[[font.{weight}]]", font)

    for out, (fa, en) in PAGES.items():
        assert docs[fa]["count"] == docs[en]["count"], f"{fa} and {en} must have the same headings"
        page = template
        if out != "index.html":  # the line-by-line comparison belongs to the cheat sheet
            page = re.sub(r"<!-- duo -->.*?<!-- /duo -->", "", page, flags=re.S)
        page = page.replace(f'class="pg" href="{out}', f'class="pg" aria-current="page" href="{out}')
        for ui, name in (("fa", fa), ("en", en)):
            for key in ("title", "intro", "body", "nav"):
                page = page.replace(f"[[{ui}.{key}]]", docs[name][key])
        (ROOT / out).write_text(page)
        print(f"{out}: {len(page) // 1024} KB, {docs[fa]['count']} sections")


main()
