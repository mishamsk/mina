import { createContext, useContext } from "react";

import type { WidgetFigure, WidgetMeasure } from "@/api";
import { Skeleton } from "@/components/ui/skeleton";
import { currencyDisplayMarker } from "@/utils/currency";

import { FigureMarker } from "./figure-marker";
import { formatFigure, isNumeric } from "./format";

/** A figure quoted in live text, with what stands between its braces, which is how the server names it. */
const quoted = /\{\{([\s\S]*?)\}\}/g;

/** What was read for the widget around live text: its figures by what stands between their braces, and its measure. */
export const FiguresContext = createContext<{
  readonly figures: ReadonlyMap<string, WidgetFigure>;
  readonly loading: boolean;
  readonly measure?: WidgetMeasure;
}>({ figures: new Map(), loading: true });

/** The size of a mono text, 0.6em a character, that fits its card's width and is no larger than the text around it. */
const fittingSize = (text: string) => ({
  fontSize: `min(1em, ${(100 / (0.6 * text.length)).toFixed(2)}cqi)`,
});

const LiveFigure = ({
  large,
  text,
}: {
  readonly large: boolean;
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
        large={large}
        state={figure?.state === "missing" ? "missing" : "failed"}
      />
    );
  }
  const words = formatFigure(figure.value, figure.type, figure.format);
  // A text reads and wraps like the words around it, digits or not.
  if (figure.type === "text") return words;
  // Only an exact amount ends in its marker, which every amount de-emphasizes.
  const marker =
    figure.format === "usd" && isNumeric(figure.type)
      ? ` ${currencyDisplayMarker("USD")}`
      : "";
  return (
    <span
      className="live-figure"
      style={large ? fittingSize(words) : undefined}
    >
      {words.slice(0, words.length - marker.length)}
      {marker && <span className="text-muted-foreground">{marker}</span>}
    </span>
  );
};

/** Text with each figure it quotes in its place, drawn only ever as text. A big number's value is `large`. */
export const LiveText = ({
  large = false,
  text,
}: {
  readonly large?: boolean;
  readonly text: string;
}) =>
  // Splitting by a pattern with one group puts what it caught at every odd place.
  text
    .split(quoted)
    .map((part, index) =>
      index % 2 ? <LiveFigure key={index} large={large} text={part} /> : part,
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
