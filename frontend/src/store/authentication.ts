import { create } from "zustand";
import { devtools } from "zustand/middleware";
import { useShallow } from "zustand/react/shallow";

import type { AuthenticationUser, HouseholdCodes } from "@/api";
import {
  apiErrorMessage,
  configureAuthenticationLifecycle,
  getAuthenticationStatus,
  getInitialization,
  initializeHousehold,
  listHouseholdConfig,
  login,
  logout,
} from "@/api";

import { cacheInitialization, readInitialization } from "../services/indexeddb";
import { hasHousehold, household, setHousehold } from "./household";
import { createSelectors } from "./selectors";

export type AuthenticationPhase =
  "unknown" | "disabled" | "unauthenticated" | "authenticated";

interface AuthenticationState {
  readonly initialized: boolean | undefined;
  readonly checkError: string | undefined;
  readonly phase: AuthenticationPhase;
  readonly user: AuthenticationUser | undefined;
}

const initialAuthenticationState: AuthenticationState = {
  initialized: undefined,
  checkError: undefined,
  phase: "unknown",
  user: undefined,
};

const authenticationStore = create<AuthenticationState>()(
  devtools(() => initialAuthenticationState, { name: "AuthenticationStore" }),
);

let pendingLogoutController: AbortController | undefined;
let authenticationGeneration = 0;

const advanceAuthenticationGeneration = (): void => {
  authenticationGeneration += 1;
};

const getAuthenticationGeneration = (): number => authenticationGeneration;

export const useAuthenticationStore = createSelectors(authenticationStore);

export const getAuthenticationSnapshot = () =>
  useAuthenticationStore.getState();

export const useAuthenticationView = () =>
  useAuthenticationStore(
    useShallow((state) => ({
      initialized: state.initialized,
      checkError: state.checkError,
      phase: state.phase,
      user: state.user,
    })),
  );

export const setAuthenticationLost = (): void => {
  advanceAuthenticationGeneration();
  useAuthenticationStore.setState(
    {
      ...initialAuthenticationState,
      phase: "unauthenticated",
    },
    false,
    "AuthenticationStore/setLost",
  );
};

export const initializeAuthenticationLifecycle = (): void => {
  configureAuthenticationLifecycle({
    getGeneration: getAuthenticationGeneration,
    onInvalid: setAuthenticationLost,
    onInitializationRequired: () => {
      advanceAuthenticationGeneration();
      setInitialization(false);
    },
  });
};

const setInitialization = (initialized: boolean): void => {
  useAuthenticationStore.setState(
    {
      initialized,
      checkError: undefined,
    },
    false,
    "AuthenticationStore/setInitialization",
  );
  // Storage is an optimization. The API remains authoritative.
  void cacheInitialization(initialized).catch(() => undefined);
};

export const checkInitialization = async (
  codes?: HouseholdCodes,
): Promise<void> => {
  // A second session can belong to a different household at this origin.
  // Never publish new units over snapshots from the previous session.
  if (hasHousehold()) {
    window.location.reload();
    return;
  }
  const generation = getAuthenticationGeneration();
  useAuthenticationStore.setState(
    {
      initialized: undefined,
      checkError: undefined,
    },
    false,
    "AuthenticationStore/checkInitialization",
  );
  const cached = await readInitialization();
  if (generation !== getAuthenticationGeneration()) return;
  if (!cached) {
    await readStatus(generation);
    return;
  }
  if (codes) {
    setHousehold(codes.base_currency, codes.inflation_country);
    useAuthenticationStore.setState(
      { initialized: true },
      false,
      "AuthenticationStore/restoreInitialization",
    );
    return;
  }

  // A different schema at this origin may need setup. Let a protected read
  // trigger initialization_required or supply choices completed meanwhile.
  const result = await listHouseholdConfig({ cache: "no-store" });
  if (generation !== getAuthenticationGeneration()) return;
  const currency = result.data?.sections.find(
    (r) => r.section === "base-currency",
  )?.value.currency;
  const country = result.data?.sections.find(
    (r) => r.section === "inflation-country",
  )?.value.country;
  if (typeof currency === "string" && typeof country === "string") {
    setHousehold(currency, country);
    setInitialization(true);
    return;
  }
  checkFailed(result.error);
};

const checkFailed = (error: unknown): void => {
  useAuthenticationStore.setState(
    {
      checkError: apiErrorMessage(
        error,
        "Household setup could not be checked.",
      ),
    },
    false,
    "AuthenticationStore/checkFailed",
  );
};
const readStatus = async (generation: number): Promise<void> => {
  const result = await getInitialization({ cache: "no-store" });
  if (generation !== getAuthenticationGeneration()) return;
  if (result.data?.initialized === false) {
    setInitialization(false);
    return;
  }
  if (result.data?.base_currency && result.data.inflation_country) {
    setHousehold(result.data.base_currency, result.data.inflation_country);
    setInitialization(true);
    return;
  }
  checkFailed(result.error);
};
export const submitInitialization = async (
  currency: string,
  country: string,
): Promise<string | undefined> => {
  const generation = getAuthenticationGeneration();
  const result = await initializeHousehold({
    body: { base_currency: currency, inflation_country: country },
  });
  if (generation !== getAuthenticationGeneration()) return;
  if (result.data?.base_currency && result.data.inflation_country) {
    // Rebuild all in-memory resources before showing the new household's units.
    await cacheInitialization(true).catch(() => undefined);
    window.location.reload();
    return;
  }
  if (result.error?.error?.code === "conflict") {
    window.location.reload();
    return;
  }
  return apiErrorMessage(result.error, "Household setup failed.");
};
export const hydrateAuthentication = async (): Promise<void> => {
  const generation = getAuthenticationGeneration();
  const result = await getAuthenticationStatus({ cache: "no-store" });
  if (generation !== getAuthenticationGeneration()) {
    return;
  }
  if (result.error) {
    throw new Error(
      apiErrorMessage(
        result.error,
        "Authentication status could not be loaded.",
      ),
    );
  }
  if (!result.data) {
    throw new Error("Authentication status returned no data.");
  }
  useAuthenticationStore.setState(
    {
      ...(result.data.enabled && !result.data.authenticated
        ? initialAuthenticationState
        : {}),
      phase: !result.data.enabled
        ? "disabled"
        : result.data.authenticated
          ? "authenticated"
          : "unauthenticated",
      user: result.data.user ?? undefined,
    },
    false,
    "AuthenticationStore/hydrate",
  );
  if (!result.data.enabled || result.data.authenticated) {
    const current = getAuthenticationSnapshot().initialized
      ? household()
      : undefined;
    const codes = result.data.household;
    if (
      !current ||
      !codes ||
      current.currency !== codes.base_currency ||
      current.country !== codes.inflation_country
    ) {
      await checkInitialization(codes);
    }
  }
};

export const loginAuthentication = async (
  email: string,
  password: string,
): Promise<
  | { readonly shellAvailable: true }
  | { readonly shellAvailable: false; readonly errorMessage: string }
> => {
  advanceAuthenticationGeneration();
  pendingLogoutController?.abort();
  pendingLogoutController = undefined;
  const result = await login({ cache: "no-store", body: { email, password } });
  if (result.error || !result.data?.authenticated) {
    try {
      await hydrateAuthentication();
      if (getAuthenticationSnapshot().phase === "disabled") {
        return { shellAvailable: true };
      }
    } catch {
      // Preserve the login response as the actionable failure.
    }
    return {
      shellAvailable: false,
      errorMessage: apiErrorMessage(
        result.error,
        "The email or password was not accepted.",
      ),
    };
  }
  useAuthenticationStore.setState(
    {
      phase: "authenticated",
      user: result.data.user ?? undefined,
    },
    false,
    "AuthenticationStore/loginSucceeded",
  );
  await checkInitialization(result.data.household);
  return { shellAvailable: true };
};

export const logoutAuthentication = async (): Promise<string | undefined> => {
  const generation = getAuthenticationGeneration();
  const controller = new AbortController();
  pendingLogoutController?.abort();
  pendingLogoutController = controller;
  const result = await logout({ signal: controller.signal });
  if (pendingLogoutController === controller) {
    pendingLogoutController = undefined;
  }
  if (
    controller.signal.aborted ||
    generation !== getAuthenticationGeneration()
  ) {
    return undefined;
  }
  if (result.error) {
    return apiErrorMessage(result.error, "Logout failed.");
  }
  advanceAuthenticationGeneration();
  const logoutGeneration = getAuthenticationGeneration();
  try {
    await hydrateAuthentication();
  } catch {
    if (logoutGeneration === getAuthenticationGeneration())
      setAuthenticationLost();
  }
  return undefined;
};
