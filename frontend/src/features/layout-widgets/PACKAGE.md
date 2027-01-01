# frontend/src/features/layout-widgets

## Purpose

- Owns the `markdown`, `divider` and `group` widget kinds and Mina's only Markdown dependency.

## Implicit Contracts

- The shared `markdown-to-jsx` setup is the only Markdown setup: raw HTML stays literal text, overrides name only standard lowercase elements and nothing uses `dangerouslySetInnerHTML`, per the [frontend rule](../../../../docs/frontend-architecture.md#package-boundaries).
- Images render only their alt text, so opening a page fetches nothing remote; links keep the library's URL sanitizer before choosing a router link for what `utils` calls an in-app path.
- Heading and footnote IDs and fragment links share a widget prefix. Link titles use the shared tooltip. Tables and code blocks have named keyboard scroll regions.
- A Markdown widget has no heading of its own, only its `title`; Markdown headings start at `h3`, or smaller at `h4` under a title inside a group; its prose styles live in `.markdown-text` in `src/styles.css`.
- Live text is set aside before Markdown is parsed, so a bar inside a figure ends no table cell and a value never becomes Markdown. Text draws the figures through `page-figures`; code, link addresses, titles, image text and heading IDs get them back as written.
- These kinds write no URL parameters and register no shortcuts, and only live text reads anything; the divider never draws through `WidgetFrame`.

## Boundaries

- Owns: Markdown rendering and its safety setup, the divider rule and the group card.
- Does not own: the stored text's validation (`internal/services/pages`), row layout, a group's inside included (widget-host), or the widget heading (widget-frame).
