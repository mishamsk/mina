import { ErrorState } from "@/components/error-state";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { ApproximateUsdAmount } from "@/features/ledger";
import { localYearMonth } from "@/utils/date";

import { UnconvertedNote } from "./unconverted-note";
import {
  retryMonthPulse,
  useMonthPulseResource,
} from "./use-month-pulse-resource";

const monthLabel = (yearMonth: string): string => {
  const [year = "0", month = "1"] = yearMonth.split("-");
  return new Intl.DateTimeFormat(undefined, {
    month: "long",
    year: "numeric",
  }).format(new Date(Number(year), Number(month) - 1, 1));
};

const PulseSkeleton = () => (
  <div className="grid gap-3 md:grid-cols-2" aria-label="Loading month pulse">
    {Array.from({ length: 2 }).map((_, index) => (
      <Card key={index} size="sm">
        <CardHeader>
          <Skeleton className="h-4 w-16" />
        </CardHeader>
        <CardContent>
          <Skeleton className="h-7 w-32" />
          <Skeleton className="mt-2 h-3 w-20" />
        </CardContent>
      </Card>
    ))}
  </div>
);

const PulseTile = ({
  amountUsd,
  label,
  unconvertedCount,
}: {
  readonly amountUsd: string;
  readonly label: string;
  readonly unconvertedCount: number;
}) => (
  <Card size="sm" data-testid="overview-pulse-tile">
    <CardHeader>
      <p className="text-muted-foreground text-sm">{label}</p>
    </CardHeader>
    <CardContent>
      <ApproximateUsdAmount
        amountUsd={amountUsd}
        className="text-xl font-bold"
      />
      <div className="mt-1">
        <UnconvertedNote count={unconvertedCount} />
      </div>
    </CardContent>
  </Card>
);

/** The `month_pulse` kind: current-month spend and income totals. */
export const MonthPulseWidget = () => {
  const month = localYearMonth();
  const pulse = useMonthPulseResource(month);
  const snapshot = pulse.snapshot;

  return (
    <div className="flex flex-col gap-3">
      <h2 className="font-heading text-base font-bold text-[var(--frame-foreground)] uppercase">
        {monthLabel(month)}
      </h2>
      {pulse.errorMessage ? (
        <ErrorState
          message={
            snapshot
              ? "Month totals could not be refreshed."
              : "Month totals could not be loaded."
          }
          details={pulse.errorMessage}
          onRetry={() => void retryMonthPulse(month)}
        />
      ) : null}
      {snapshot ? (
        <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-1">
          <PulseTile
            label="Spend"
            amountUsd={snapshot.monthTotals.spend.amount_usd}
            unconvertedCount={snapshot.monthTotals.spend.unconverted_count}
          />
          <PulseTile
            label="Income"
            amountUsd={snapshot.monthTotals.income.amount_usd}
            unconvertedCount={snapshot.monthTotals.income.unconverted_count}
          />
        </div>
      ) : pulse.errorMessage ? null : (
        <PulseSkeleton />
      )}
    </div>
  );
};
