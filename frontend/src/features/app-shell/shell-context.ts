import {
  Calendar,
  CardText,
  Folder,
  Hash,
  Home,
  Inbox,
  ListBox,
  Notes,
  User,
  Wallet,
} from "pixelarticons/react";
import { createContext, useContext } from "react";

import type { ShellResponse } from "@/api";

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
const icons: Readonly<Record<string, typeof Home>> = {
  overview: Home,
  transactions: ListBox,
  review: Inbox,
  accounts: Wallet,
  recurring: Calendar,
  categories: Folder,
  tags: Hash,
  members: User,
  templates: CardText,
};
export const pageIcon = (role?: string) => (role && icons[role]) || Notes;
