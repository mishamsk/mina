import { createContext, useContext } from "react";

import type { useAccountHeaderResource } from "./use-account-register-resource";

export interface ToggleNotice {
  readonly message: string;
  readonly tone: "error" | "success" | "warning";
}

export type AccountDetail =
  | { readonly prefix: string; readonly showRegister: boolean }
  | {
      readonly accountId: number;
      readonly header: ReturnType<typeof useAccountHeaderResource>;
      readonly notice?: ToggleNotice;
      readonly setNotice: (notice?: ToggleNotice) => void;
    };

export const AccountDetailContext = createContext<AccountDetail | undefined>(
  undefined,
);

export const useAccountDetail = () => {
  const scope = useContext(AccountDetailContext);
  if (!scope) throw new Error("Account widgets require an account or group");
  return scope;
};
