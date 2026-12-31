import * as React from "react";

import { cn } from "@/lib/utils";

/** A block in the shape of what is loading; `inline` stands in a line of text. */
function Skeleton({
  className,
  inline = false,
  ...props
}: React.ComponentProps<"div"> & { readonly inline?: boolean }) {
  const Block = inline ? "span" : "div";
  return (
    <Block
      data-slot="skeleton"
      aria-hidden="true"
      className={cn("pixel-skeleton", inline && "inline-block", className)}
      {...props}
    />
  );
}

export { Skeleton };
