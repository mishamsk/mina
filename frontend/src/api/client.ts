import type { ApiError } from "./generated";
import { client } from "./generated/client.gen";

export const apiErrorEnvelope = (
  error: unknown,
): { readonly code: string; readonly message: string } | undefined => {
  if (
    typeof error === "object" &&
    error !== null &&
    "error" in error &&
    typeof error.error === "object" &&
    error.error !== null &&
    "code" in error.error &&
    typeof error.error.code === "string" &&
    "message" in error.error &&
    typeof error.error.message === "string"
  ) {
    return { code: error.error.code, message: error.error.message };
  }
  return undefined;
};

export interface NetworkFailure {
  readonly kind: "network_failure";
  readonly message: string;
  readonly cause: unknown;
}

const defaultNetworkFailureMessage = "Network request failed";
export const apiMutationCompletedEvent = "mina:api-mutation-completed";

const requestAuthenticationGenerations = new WeakMap<Request, number>();
let authenticationLifecycle: AuthenticationLifecycle | undefined;

export interface AuthenticationLifecycle {
  readonly getGeneration: () => number;
  readonly onInitializationRequired: () => void;
  readonly onInvalid: () => void;
}

export const configureAuthenticationLifecycle = (
  lifecycle: AuthenticationLifecycle,
): void => {
  authenticationLifecycle = lifecycle;
};

export const getApiBaseUrl = (): string => {
  if (globalThis.location?.origin) {
    return globalThis.location.origin;
  }
  return "";
};

export const isNetworkFailure = (value: unknown): value is NetworkFailure =>
  typeof value === "object" &&
  value !== null &&
  "kind" in value &&
  value.kind === "network_failure";

export const normalizeNetworkFailure = (cause: unknown): NetworkFailure => ({
  cause,
  kind: "network_failure",
  message:
    cause instanceof Error ? cause.message : defaultNetworkFailureMessage,
});

export const configureApiClient = (baseUrl = getApiBaseUrl()): void => {
  client.setConfig({ baseUrl });
};

client.interceptors.request.use((request) => {
  request.headers.set("X-Mina-Client-Surface", "web-ui");
  if (authenticationLifecycle) {
    requestAuthenticationGenerations.set(
      request,
      authenticationLifecycle.getGeneration(),
    );
  }
  return request;
});

client.interceptors.response.use((response, request) => {
  if (request.method !== "GET") {
    window.dispatchEvent(new Event(apiMutationCompletedEvent));
  }
  return response;
});

client.interceptors.error.use((error, response, request) => {
  if (response) {
    if (
      request !== undefined &&
      authenticationLifecycle !== undefined &&
      requestAuthenticationGenerations.get(request) ===
        authenticationLifecycle.getGeneration()
    ) {
      if (response.status === 401) {
        authenticationLifecycle.onInvalid();
      } else if (
        apiErrorEnvelope(error)?.code ===
        ("initialization_required" satisfies ApiError["code"])
      ) {
        authenticationLifecycle.onInitializationRequired();
      }
    }
    return error;
  }
  return normalizeNetworkFailure(error);
});

configureApiClient();

export { client as apiClient };
