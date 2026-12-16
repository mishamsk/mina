import { createContext, useContext } from "react";

import type { PageSummary, ShellResponse } from "@/api";

export interface ShellView {
  errorMessage?: string;
  data?: ShellResponse;
  retry: () => void;
  pending: boolean;
}
export const ShellContext = createContext<ShellView | undefined>(undefined);
export const useShell = () => {
  const shell = useContext(ShellContext);
  if (!shell) throw new Error("Missing shell");
  return shell;
};
export const pagePath = (p: PageSummary) =>
  p.source === "custom" ? "/pages/" + p.id : "/" + p.id;
