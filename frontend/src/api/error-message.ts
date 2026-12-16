import { apiErrorEnvelope, isNetworkFailure } from "./client";

const defaultApiErrorMessage = "The API request failed.";

export const apiErrorMessage = (
  error: unknown,
  fallback = defaultApiErrorMessage,
): string => {
  if (isNetworkFailure(error)) {
    return error.message;
  }
  const envelope = apiErrorEnvelope(error);
  if (envelope) {
    return envelope.message;
  }
  return fallback;
};

export const apiErrorDetails = (
  error: unknown,
  fallback = defaultApiErrorMessage,
): string => {
  if (isNetworkFailure(error)) {
    return error.message;
  }
  const envelope = apiErrorEnvelope(error);
  if (envelope) {
    return JSON.stringify(envelope, null, 2);
  }
  return fallback;
};
