export const UnconvertedNote = ({ count }: { readonly count: number }) =>
  count > 0 ? (
    <span className="text-muted-foreground text-xs">{count} unconverted</span>
  ) : null;
