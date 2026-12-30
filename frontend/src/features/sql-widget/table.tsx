import { useRef } from "react";

import type { FigureFormat, SqlWidgetConfig, SqlWidgetResult } from "@/api";
import { AmountText } from "@/features/ledger";
import { formatFigure, isNumeric, numberText } from "@/features/page-figures";
import { useRovingRows } from "@/hooks/use-roving-rows";

type ColumnType = SqlWidgetResult["columns"][number]["type"];

const instantWithEra = new Intl.DateTimeFormat(undefined, {
  era: "short",
  year: "numeric",
  month: "numeric",
  day: "numeric",
  hour: "numeric",
  minute: "numeric",
  second: "numeric",
});
const reportInstant = (value: string) => {
  const date = new Date(value);
  return date.getFullYear() <= 0
    ? instantWithEra.format(date)
    : date.toLocaleString();
};

const alignment = (type: ColumnType) =>
  isNumeric(type) ? "text-right" : "text-left";

const Cell = ({
  format,
  type,
  value,
}: {
  readonly format?: FigureFormat;
  readonly type: ColumnType;
  readonly value: string | null;
}) => {
  if (value === null) return "—";
  if (type === "instant") return reportInstant(value);
  if (!isNumeric(type)) return formatFigure(value, type, format);
  if (format === "usd") {
    return (
      <AmountText
        amount={{ amount: value, currency: "USD" }}
        positiveSign={false}
        tone="neutral"
      />
    );
  }
  return format ? formatFigure(value, type, format) : numberText(value);
};

export const ReportTable = ({
  formats = {},
  result: { columns, rows },
}: {
  readonly formats?: SqlWidgetConfig["formats"];
  readonly result: SqlWidgetResult;
}) => {
  const containerRef = useRef<HTMLDivElement>(null);
  const rowProps = useRovingRows({
    containerRef,
    rowSelector: rows.length ? "tbody tr" : "thead tr",
    onKeyDown: (_, _row, event) => {
      if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
      event.preventDefault();
      containerRef.current?.scrollBy({
        left: event.key === "ArrowLeft" ? -100 : 100,
      });
    },
  });
  return (
    <div ref={containerRef} className="paper:overflow-visible overflow-x-auto">
      <table className="paper:text-[12.5px] w-full font-mono text-sm">
        <thead
          className={
            "bg-[var(--table-header)] text-xs" +
            (rows.length ? " @max-md:sr-only" : "")
          }
        >
          <tr
            {...(!rows.length && rowProps(0))}
            className="compact-shell:scroll-mb-[calc(5.5rem+env(safe-area-inset-bottom))] focus-visible:outline-ring focus-visible:outline-2 focus-visible:-outline-offset-2"
          >
            {columns.map(({ name, type }, i) => (
              <th
                scope="col"
                key={i}
                className={alignment(type) + " paper:py-[3px] px-3 py-2"}
              >
                {name}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row, i) => (
            <tr
              key={i}
              {...rowProps(i)}
              className="compact-shell:scroll-mb-[calc(5.5rem+env(safe-area-inset-bottom))] focus-visible:outline-ring even:bg-[var(--band)] focus-visible:outline-2 focus-visible:-outline-offset-2 @max-md:block @max-md:py-2"
            >
              {columns.map(({ name, type }, j) => {
                const cell = row[j];
                return (
                  <td
                    key={j}
                    className={
                      alignment(type) +
                      " paper:py-[3px] px-3 py-2 wrap-anywhere whitespace-pre-wrap @max-md:flex @max-md:justify-between @max-md:gap-3 @max-md:py-1"
                    }
                  >
                    <span
                      aria-hidden
                      className="hidden max-w-1/2 shrink-0 text-left font-bold @max-md:inline"
                    >
                      {name}
                    </span>
                    <span
                      className={
                        isNumeric(type) ? "whitespace-nowrap" : undefined
                      }
                    >
                      <Cell
                        format={formats[name]}
                        type={type}
                        value={cell ?? null}
                      />
                    </span>
                  </td>
                );
              })}
            </tr>
          ))}
        </tbody>
      </table>
      {!rows.length && <p className="p-4">No rows returned.</p>}
    </div>
  );
};
