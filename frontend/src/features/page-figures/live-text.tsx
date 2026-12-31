import { createContext, useContext } from "react";

import type { WidgetFigure, WidgetMeasure } from "@/api";
import { Skeleton } from "@/components/ui/skeleton";

import { FigureMarker } from "./figure-marker";
import { formatFigure } from "./format";

/** A figure quoted in live text, with what stands between its braces, which is how the server names it. */
const quoted = /\{\{([\s\S]*?)\}\}/g;

/** What was read for the widget around live text: its figures by what stands between their braces, and its measure. */
export const FiguresContext = createContext<{
  readonly figures: ReadonlyMap<string, WidgetFigure>;
  readonly loading: boolean;
  readonly measure?: WidgetMeasure;
}>({ figures: new Map(), loading: true });

const LiveFigure = ({
  largeMarker,
  text,
}: {
  readonly largeMarker: boolean;
  readonly text: string;
}) => {
  const { figures, loading } = useContext(FiguresContext);
  const figure = figures.get(text);
  if (!figure && loading) {
    return <Skeleton inline className="h-[1em] w-[4.2em] align-[-0.12em]" />;
  }
  if (figure?.state !== "value" || figure.value === undefined) {
    return (
      <FigureMarker
        large={largeMarker}
        state={figure?.state === "missing" ? "missing" : "failed"}
      />
    );
  }
  const words = formatFigure(figure.value, figure.type, figure.format);
  // A text reads and wraps like the words around it, digits or not.
  return figure.type === "text" ? (
    words
  ) : (
    <span className="live-figure">{words}</span>
  );
};

/** Text with each figure it quotes in its place. A value is only ever drawn as text. */
export const LiveText = ({
  largeMarker = false,
  text,
}: {
  readonly largeMarker?: boolean;
  readonly text: string;
}) =>
  // Splitting by a pattern with one group puts what it caught at every odd place.
  text
    .split(quoted)
    .map((part, index) =>
      index % 2 ? (
        <LiveFigure key={index} largeMarker={largeMarker} text={part} />
      ) : (
        part
      ),
    );

/** Whether some figure of the text has not been read yet. */
export const useFiguresPending = (text: string): boolean => {
  const { figures, loading } = useContext(FiguresContext);
  return (
    loading &&
    [...text.matchAll(quoted)].some(([, figure = ""]) => !figures.has(figure))
  );
};

/**
 * Takes the figures out of text another parser reads, so the bar inside one ends no table cell. `restore` writes the
 * figures of any part of `text` back.
 */
export const setFiguresAside = (source: string) => {
  const aside: string[] = [];
  return {
    restore: (part: string) =>
      part.replace(
        /\uE000(\d+)\uE001/g,
        (_, index) => aside[Number(index)] ?? "",
      ),
    text: source.replace(
      quoted,
      (figure) => `\uE000${aside.push(figure) - 1}\uE001`,
    ),
  };
};
