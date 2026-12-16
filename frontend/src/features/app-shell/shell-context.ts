import {
  Calendar,
  CardText,
  Folder,
  Hash,
  Home,
  ListBox,
  Notes,
  User,
  Wallet,
} from "pixelarticons/react";
import { createContext, useContext } from "react";

import type { PageSummary, ShellResponse } from "@/api";

export interface ShellView {
  errorDetails?: string;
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

const icons: Readonly<Record<string, typeof Home>> = {
  overview: Home,
  transactions: ListBox,
  accounts: Wallet,
  recurring: Calendar,
  categories: Folder,
  tags: Hash,
  members: User,
  templates: CardText,
};
export const pageIcon = (id: string) => icons[id] ?? Notes;
export const pageDestination = (page: PageSummary, search: string) =>
  page.id === "transactions"
    ? { pathname: "/transactions", search }
    : pagePath(page);
