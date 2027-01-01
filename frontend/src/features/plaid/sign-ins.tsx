import { Check, Close } from "pixelarticons/react";
import { useEffect, useEffectEvent } from "react";

import type { ProviderResponse, ProviderSignIn } from "@/api";
import { ActionButton, ActionFailure } from "@/components/action-button";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { bankAccountTitle } from "@/features/provider-status";
import { SettingsCardHeading } from "@/features/setting-fields";
import { formatInstantDateTime } from "@/utils/date";

import { plaid } from "./provider";
import type { PlaidActions } from "./use-plaid-actions";
import { signInWords } from "./words";

/** One sign-in that waits: for the person at the bank, or for an answer about what it found. */
const SignIn = ({
  actions,
  bankName,
  onCheck,
  signIn,
}: {
  readonly actions: PlaidActions;
  /** The bank of a repair. */
  readonly bankName: string | undefined;
  readonly onCheck: () => void;
  readonly signIn: ProviderSignIn;
}) => {
  const decide = (accept: boolean) =>
    void actions.run({
      at: signIn.handle,
      call: () => plaid.decideSignIn(signIn.handle, accept),
      failure: "The answer could not be saved.",
      notice: ({ state }) => signInWords[state],
    });
  const asks = signIn.state === "looks_like_existing";
  return (
    <Card data-testid="plaid-sign-in">
      <CardHeader>
        <SettingsCardHeading>
          {asks ? "This bank looks connected already" : "Finish at the bank"}
        </SettingsCardHeading>
      </CardHeader>
      <CardContent className="grid gap-3 font-sans text-sm">
        {asks ? (
          <>
            <p>The sign-in found accounts that Mina already knows:</p>
            <ul className="list-disc pl-5">
              {signIn.matches.map((match, index) => (
                <li key={index}>
                  {match.bank_name}:{" "}
                  {bankAccountTitle({
                    last_digits: match.last_digits,
                    name: match.account_name,
                  })}
                </li>
              ))}
            </ul>
            <p>
              Connecting it again uses one more connection of your Plaid plan.
              To fix a connection, repair it instead.
            </p>
          </>
        ) : (
          <p>
            {bankName ? `Sign in to ${bankName}` : "Sign in to your bank"} on
            Plaid’s page in the other browser tab, then come back here. That
            page works until {formatInstantDateTime(signIn.expires_at)}.
          </p>
        )}
        <div className="flex flex-wrap gap-3">
          {asks ? (
            <>
              <ActionButton
                pending={actions.pending}
                onClick={() => decide(false)}
              >
                <Close aria-hidden="true" />
                Do not connect
              </ActionButton>
              <ActionButton
                pending={actions.pending}
                onClick={() => decide(true)}
              >
                <Check aria-hidden="true" />
                Connect anyway
              </ActionButton>
            </>
          ) : (
            <ActionButton pending={actions.pending} onClick={onCheck}>
              <Check aria-hidden="true" />
              Check now
            </ActionButton>
          )}
        </div>
        <ActionFailure message={actions.failureAt(signIn.handle)} />
      </CardContent>
    </Card>
  );
};

/** The sign-ins in progress. Each waiting one is checked once whenever the browser returns to this tab. */
export const SignIns = ({
  actions,
  status,
}: {
  readonly actions: PlaidActions;
  readonly status: ProviderResponse;
}) => {
  const check = (signIn: ProviderSignIn, asked: boolean) =>
    actions.run({
      at: signIn.handle,
      call: () => plaid.checkSignIn(signIn.handle),
      failure: "The sign-in could not be checked.",
      notice: ({ state }) =>
        state === "looks_like_existing" || (state === "pending" && !asked)
          ? undefined
          : signInWords[state],
    });
  const onReturn = useEffectEvent(async () => {
    for (const signIn of status.sign_ins) {
      if (signIn.state === "pending") await check(signIn, false);
    }
  });
  useEffect(() => {
    const listener = () => void onReturn();
    window.addEventListener("focus", listener);
    return () => window.removeEventListener("focus", listener);
  }, []);

  return status.sign_ins.map((signIn) => (
    <SignIn
      key={signIn.handle}
      actions={actions}
      bankName={
        status.connections.find(
          ({ handle }) => handle === signIn.connection_handle,
        )?.bank_name
      }
      onCheck={() => void check(signIn, true)}
      signIn={signIn}
    />
  ));
};
