/** Says how many records a USD sum left out for lack of a USD amount, and nothing when it left out none. */
export const UnconvertedDisclosure = ({
  count,
  label,
}: {
  readonly count: number;
  readonly label?: string;
}) =>
  count > 0 ? (
    <span className="text-muted-foreground text-xs">
      {label ? `${label}: ` : ""}
      {count} unconverted
    </span>
  ) : null;
