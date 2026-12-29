import { Markdown, type MarkdownToJSX } from "markdown-to-jsx/react";
import type { ComponentProps } from "react";
import { Link } from "react-router";

import type { MarkdownWidgetConfig } from "@/api";
import { Tooltip } from "@/components/tooltip";
import { Checkbox } from "@/components/ui/checkbox";
import { WidgetFrame } from "@/features/widget-frame";
import type { WidgetProps } from "@/models/page-definition";
import { isInAppPath } from "@/utils/link";

/** In-app paths navigate without a reload; every other URL the sanitizer kept is a native link. */
const MarkdownLink = ({
  href,
  prefix,
  title,
  ...link
}: ComponentProps<"a"> & { readonly prefix: string }) => {
  const anchor =
    href !== undefined && isInAppPath(href) ? (
      <Link to={href} {...link} />
    ) : (
      <a
        href={href?.startsWith("#") ? `#${prefix}${href.slice(1)}` : href}
        {...link}
      />
    );
  return title ? (
    <Tooltip asChild label={title}>
      {anchor}
    </Tooltip>
  ) : (
    anchor
  );
};

const MarkdownImage = ({ alt }: ComponentProps<"img">) => alt;

const MarkdownTaskBox = ({ checked }: ComponentProps<"input">) => (
  <Checkbox
    checked={checked}
    disabled
    className="mr-1 inline-flex align-middle after:hidden disabled:cursor-default disabled:opacity-100 disabled:shadow-[var(--shadow-chip)]!"
  />
);

const MarkdownTable = (table: ComponentProps<"table">) => (
  <div
    role="region"
    aria-label="Markdown table"
    tabIndex={0}
    className="overflow-x-auto"
  >
    <table {...table} />
  </div>
);

/**
 * The one Markdown setup: raw HTML stays literal text, nothing evaluates expressions, and a leading `---` is a rule.
 * Headings rank below the widget's `h2`, images show their alt text so nothing remote loads, task boxes are read-only
 * and wide tables scroll inside the card. Override components are module-level: one created per call would remount its
 * element on every render, losing scroll and focus.
 */
const options = (prefix: string): MarkdownToJSX.Options => ({
  disableFrontmatter: true,
  disableParsingRawHTML: true,
  forceBlock: true,
  forceWrapper: true,
  slugify: (text, slugify) => prefix + slugify(text),
  overrides: {
    a: { component: MarkdownLink, props: { prefix } },
    h1: { component: "h3" },
    h2: { component: "h4" },
    h3: { component: "h5" },
    h4: { component: "h6" },
    h5: { component: "h6" },
    img: { component: MarkdownImage },
    input: { component: MarkdownTaskBox },
    pre: { props: { role: "region", "aria-label": "Code block", tabIndex: 0 } },
    table: { component: MarkdownTable },
  },
});

/** The household's Markdown text in a card, headed only by a widget title; it reads nothing and has no loading state. */
export const MarkdownWidget = ({
  config,
  widgetId,
}: WidgetProps<MarkdownWidgetConfig>) => (
  <WidgetFrame className="flex min-w-0 flex-col gap-3">
    <Markdown
      options={options(`markdown-${widgetId}-`)}
      className="markdown-text bg-card text-card-foreground min-w-0 border-2 border-[var(--border-ink)] p-4 shadow-[var(--shadow-pixel)]"
    >
      {config.text}
    </Markdown>
  </WidgetFrame>
);
