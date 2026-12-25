import { Markdown, type MarkdownToJSX } from "markdown-to-jsx/react";
import type { ComponentProps } from "react";
import { Link } from "react-router";

import type { MarkdownWidgetConfig } from "@/api";
import { WidgetFrame, widgetTitle } from "@/features/widget-frame";
import type { WidgetProps } from "@/models/page-definition";
import { isInAppPath } from "@/utils/link";

/** In-app paths navigate without a reload; every other URL the sanitizer kept is a native link. */
const MarkdownLink = ({ href, ...link }: ComponentProps<"a">) =>
  href !== undefined && isInAppPath(href) ? (
    <Link to={href} {...link} />
  ) : (
    <a href={href} {...link} />
  );

/**
 * The one Markdown setup: raw HTML stays literal text, nothing evaluates expressions, and a leading `---` is a rule.
 * Headings rank below the widget's `h2`, images show their alt text so nothing remote loads, task boxes are read-only
 * and wide tables scroll inside the card.
 */
const options: MarkdownToJSX.Options = {
  disableFrontmatter: true,
  disableParsingRawHTML: true,
  forceBlock: true,
  forceWrapper: true,
  overrides: {
    a: MarkdownLink,
    h1: { component: "h3" },
    h2: { component: "h4" },
    h3: { component: "h5" },
    h4: { component: "h6" },
    h5: { component: "h6" },
    img: ({ alt }: ComponentProps<"img">) => alt,
    input: (input: ComponentProps<"input">) => <input {...input} disabled />,
    table: (table: ComponentProps<"table">) => (
      <div className="overflow-x-auto">
        <table {...table} />
      </div>
    ),
  },
};

/** The household's Markdown text in a card, headed by its widget id; it reads nothing and has no loading state. */
export const MarkdownWidget = ({
  config,
  widgetId,
}: WidgetProps<MarkdownWidgetConfig>) => (
  <WidgetFrame
    title={widgetTitle(widgetId)}
    className="flex min-w-0 flex-col gap-3"
  >
    <Markdown
      options={options}
      className="markdown-text bg-card text-card-foreground min-w-0 border-2 border-[var(--border-ink)] p-4 shadow-[var(--shadow-pixel)]"
    >
      {config.text}
    </Markdown>
  </WidgetFrame>
);
