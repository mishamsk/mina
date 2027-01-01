import { type KeyboardEvent, useId, useState } from "react";

import type { InputWidgetConfig, PageValueVariable } from "@/api";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { formatFigure } from "@/features/page-figures";
import { inputText, usePageInput } from "@/features/page-names";
import { WidgetCard, WidgetFrame } from "@/features/widget-frame";
import { cn } from "@/lib/utils";
import type { WidgetProps } from "@/models/page-definition";
import { formatFullCivilDate } from "@/utils/date";

/** How many choices are buttons before they become a select. */
const buttonLimit = 4;

const entryRules: {
  readonly [TType in Exclude<PageValueVariable["type"], "text">]: {
    readonly pattern: RegExp;
    readonly reason: string;
  };
} = {
  date: { pattern: /^\d{4}-\d{2}-\d{2}$/, reason: "Enter a date." },
  integer: { pattern: /^-?\d{1,18}$/, reason: "Enter a whole number." },
  decimal: {
    pattern: /^-?\d{1,10}(\.\d{1,8})?$/,
    reason: "Enter a number.",
  },
};

/** What is typed stays apart from the value until it applies. */
const useEntry = (
  variable: PageValueVariable | undefined,
  apply: (value: string) => void,
) => {
  const [typed, setTyped] = useState<string>();
  const [reason, setReason] = useState<string>();
  const type = (text?: string) => {
    setTyped(text);
    setReason(undefined);
  };
  return {
    reason,
    typed,
    type,
    commit: () => {
      if (typed === undefined || !variable || variable.type === "text") return;
      const text = typed.trim();
      const rule = entryRules[variable.type];
      if (!rule.pattern.test(text)) {
        setReason(rule.reason);
        return;
      }
      type(undefined);
      apply(inputText(variable, text));
    },
  };
};

/** Shows one page value under the variable's label and sets it for the session. */
export const InputControlWidget = ({
  config: { choices: written, variable: id },
  pageRead,
}: WidgetProps<InputWidgetConfig>) => {
  const input = usePageInput(pageRead, id);
  const variable = input?.variable;
  const { commit, reason, type, typed } = useEntry(variable, (value) =>
    input?.set(value),
  );
  const fieldId = useId();
  if (!input || !variable) return null;
  const labelId = `${fieldId}-label`;
  const reasonId = `${fieldId}-reason`;
  const choices = written && [
    ...new Set([
      ...written.map((choice) => inputText(variable, choice)),
      input.own,
    ]),
  ];
  // Another control of the same variable may hold a value that is not among these choices.
  const offered = choices && [...new Set([...choices, input.value])];
  const reading = (value: string) => formatFigure(value, variable.type);

  const reset = () => {
    type(undefined);
    input.set();
    // The button leaves with the difference, so focus goes to the control, or to the choice it put back.
    document.getElementById(fieldId)?.focus();
  };
  const onKeyDown = (event: KeyboardEvent) => {
    if (event.key === "Enter") commit();
    if (event.key === "Escape" && typed !== undefined) {
      event.stopPropagation();
      type(undefined);
    }
  };

  return (
    <WidgetFrame className="flex min-w-0 flex-col gap-3">
      <WidgetCard
        padding="p-3 paper:p-0"
        className="paper:border-0 paper:shadow-none"
      >
        <div className="paper:hidden flex flex-col items-start gap-1">
          {offered ? (
            <span id={labelId} className="font-mono text-xs font-semibold">
              {variable.label}
            </span>
          ) : (
            <label
              htmlFor={fieldId}
              className="font-mono text-xs font-semibold wrap-anywhere"
            >
              {variable.label}
            </label>
          )}
          <div className="flex max-w-full flex-wrap items-center gap-2">
            {!offered ? (
              <input
                id={fieldId}
                aria-describedby={reason ? reasonId : undefined}
                aria-invalid={reason ? true : undefined}
                className={cn(
                  "bg-card text-foreground aria-invalid:border-destructive h-9 max-w-full border-2 border-[var(--border-ink)] px-2 font-mono text-sm shadow-[var(--shadow-pixel)]",
                  variable.type === "date"
                    ? "w-42"
                    : "w-30 text-right tabular-nums",
                )}
                onBlur={commit}
                onChange={(event) => type(event.target.value)}
                onKeyDown={onKeyDown}
                value={typed ?? input.value}
                {...(variable.type === "date"
                  ? { type: "date", max: "9999-12-31" }
                  : { type: "text", inputMode: "decimal" })}
              />
            ) : (choices?.length ?? 0) > buttonLimit ? (
              <Select value={input.value} onValueChange={input.set}>
                <SelectTrigger
                  id={fieldId}
                  aria-labelledby={labelId}
                  className="max-w-full min-w-44"
                >
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {offered.map((choice) => (
                    <SelectItem key={choice} value={choice}>
                      {reading(choice)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            ) : (
              <div
                role="group"
                aria-labelledby={labelId}
                className="flex min-w-0 flex-wrap gap-2"
              >
                {offered.map((choice) => (
                  <Button
                    key={choice}
                    id={choice === input.own ? fieldId : undefined}
                    type="button"
                    size="xs"
                    variant="outline"
                    aria-pressed={choice === input.value}
                    className="aria-pressed:bg-primary aria-pressed:text-primary-foreground h-auto min-h-6 max-w-full shrink text-left wrap-anywhere whitespace-normal normal-case"
                    onClick={() => input.set(choice)}
                  >
                    {reading(choice)}
                  </Button>
                ))}
              </div>
            )}
            {input.value !== input.own ? (
              <Button type="button" size="xs" variant="outline" onClick={reset}>
                Reset
              </Button>
            ) : null}
          </div>
          {reason ? (
            <p
              id={reasonId}
              role="alert"
              className="text-destructive font-body text-xs"
            >
              {reason}
            </p>
          ) : null}
        </div>
        <p className="paper:block hidden font-mono text-sm wrap-anywhere">
          {variable.label}:{" "}
          {variable.type === "date"
            ? formatFullCivilDate(input.value)
            : reading(input.value)}
        </p>
      </WidgetCard>
    </WidgetFrame>
  );
};
