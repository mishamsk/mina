# Plaid

This document is the ground truth for Mina's Plaid provider: what it asks of Plaid, what it keeps, and how Plaid's behavior maps onto the provider contract. [Import and match link semantics](import-semantics.md) owns everything that is not specific to Plaid; [settings architecture](settings-architecture.md) owns where state lives; [Plaid testing](PLAID-TESTING.md) owns recordings and test design.

## Scope

- The provider id is `plaid`, and it is the `external_system` of every bank line it imports.
- Mina uses the Transactions product only, for United States institutions, with one set of Plaid keys.
- Mina only calls out to Plaid. It receives no webhooks: they need Mina to be reachable from the internet, and there is no plan to lift this limitation. Everything a webhook would say is read during loads and refreshes.
- Not used: Auth and real account numbers, real-time Balance, Transactions Refresh, Investments, and any Plaid script inside Mina's pages.

## Configuration

- `MINA_PLAID_CLIENT_ID` and `MINA_PLAID_SECRET` come from the environment only. They are never stored, shown, logged, or returned; settings show only whether each is set.
- `[plaid] environment` (`MINA_PLAID_ENVIRONMENT`) is `sandbox`, the default, or `production`.
- `[plaid] load_schedule_utc` (`MINA_PLAID_LOAD_SCHEDULE_UTC`) is a five-field UTC schedule, validated at startup like the other schedules. It is empty by default, and loads then run only when asked.
- Plaid is configured when both keys are present. Otherwise the provider is off and reports which key is missing; a partial setup never stops Mina from starting, and without keys Mina behaves as if the provider did not exist.
- Mina passes the keys, the environment, and the API version to the SDK explicitly. The SDK's own reading of the process environment and its Production default are never relied on.
- Nothing about Plaid is household config.

## Provider Configuration

- Plaid's [provider configuration](settings-architecture.md#provider-configuration) holds the connections and nothing else. Every sign-in sends Plaid one fixed `client_user_id`, because one set of keys serves one household.
- A connection holds the handle Mina minted for it, kept through repairs, the access token, Plaid's Item id, the institution's id and name, the environment it was made in, and its bank accounts.
- A bank account holds the handle Mina minted for it, kept while Plaid's id for it stays the same, Plaid's account id, the bank's name for it, its last digits, type, and subtype, and its mapping: the Mina account's id, creation time, and display name with the first day, or do not import, or undecided.
- A connection made in another environment is kept and ignored.
- It is written only on connect, repair, mapping change, and disconnect.
- Losing it means connecting each bank again and mapping by hand; imported transactions stay. An older copy still works for the connections it holds unless they were removed since, and connections made after that copy stay at Plaid unknown to Mina. It also brings back the mappings and first days of its day, so they are checked before the next load.

## Connecting a Bank

- Mina uses [Hosted Link](https://plaid.com/docs/link/hosted-link/): the person signs in on Plaid's own page, and Mina learns the result by asking.
- Start creates a link token with `hosted_link`, the `transactions` product, country `US`, `transactions.days_requested` of 730, and the fixed `client_user_id`, with no webhook, no `redirect_uri`, and no completion redirect. It answers with the sign-in handle, Plaid's hosted address, and its expiry; the address is valid for 30 minutes.
- Two years of history are always requested, because the amount of history is fixed once a connection exists.
- A check calls `/link/token/get` once. A finished session carries a public token, the institution, and the accounts; the public token is valid for 30 minutes.
- Before exchanging, Mina compares the result with the saved connections. Same institution with any account of the same name and last digits looks like an existing connection, and the check answers so with what matched.
- Accepting first verifies that provider configuration can be written, then exchanges the public token, saves the connection at once with the bank and the accounts the finished sign-in carried, and only then reads `/item/get` and `/accounts/get`, which add health, consent, and balances. Completion is serialized for each sign-in, so two checks cannot both exchange.
- A save that fails after the exchange is reported as it is: Plaid holds a connection that Mina does not, and Plaid's dashboard shows it. Nothing is retried and nothing is removed at Plaid. When the exchange gets no answer, Mina reports that it cannot know whether a connection was made and that Plaid's dashboard shows it.
- An abandoned or expired sign-in leaves nothing in Mina.
- After any second sign-in at an institution, accepted or not, Mina re-reads the health of its other connections there, because some banks cancel the older sign-in.

## Health and Repair

- Every load and every refresh calls `/item/get` for each connection: an Item error such as `ITEM_LOGIN_REQUIRED` means needs repair, and `consent_expiration_time` is the consent expiry. A consent that expires within 30 days is reported as expiring.
- Repair is Hosted Link in [update mode](https://plaid.com/docs/link/update-mode/): a link token made with the connection's access token, no products, and account selection enabled. It keeps the Item and its token, and nothing is exchanged afterwards.
- A repair is finished once Mina has read the account list again with `/accounts/get` and saved it. Plaid's account ids can change, and the person may have shared more accounts or fewer; an account that is no longer shared keeps its mapping and its imported lines.
- A bank account that comes back under a new id is a new undecided account with a suggested mapping.
- Disconnect calls `/item/remove`. The connection leaves provider configuration only when Plaid confirms or answers that the Item does not exist.
- Connecting again as new is needed only when the Item no longer exists at Plaid or provider configuration was lost. It is an ordinary connect.

## Reading Changes

- A read pages `/transactions/sync` for the whole Item with `count` 500 and the original description included, from the position it is given, until `has_more` is false. The next position is the last page's `next_cursor`, which Plaid keeps valid for at least a year.
- Plaid's answer to a cursor it no longer accepts is position not accepted, and the load then reads from the start. No other error, and no age, makes Mina give up a position.
- `TRANSACTIONS_SYNC_MUTATION_DURING_PAGINATION` restarts the read from the position it began with.
- `TRANSACTIONS_SYNC_ITEM_LIMIT_EXCEEDED` is reported on the connection and never retried automatically.
- `added` and `modified` are added and changed lines, and `removed` gives removed ids. `pending_transaction_id` is the id a line replaces. Plaid sends the removal and the line that replaces it within one update, not always on one page.
- Each line keeps its object from `added` or `modified` as Plaid sent it, with `account_id`, `transaction_id`, Plaid's own amount sign, and fields the SDK does not know.
- The amount is Plaid's amount negated, because Plaid counts money leaving the account as positive. The currency is `iso_currency_code`; a line with only an unofficial currency code cannot be booked.
- The authorized day and time are `authorized_date` and `authorized_datetime`; the bank's day and time are `date` and `datetime`. `pending` tells pending from posted.
- The description is `original_description`, else `name`; the merchant is `merchant_name`; the bank's category is `personal_finance_category`.
- `transactions_update_status` gives readiness: `NOT_READY` is not ready, and only `HISTORICAL_UPDATE_COMPLETE` means the history is complete.
- The period the bank returned runs from the earliest bank day of a read from the start to the day of the read.
- Bank balances come from `/accounts/get`, which is free and cached at Plaid, as `balances.current`.
- Plaid issues a new `transaction_id` for the same spend on a new Item, and a new `account_id` for every account. Mina compares ids first and never assumes either.

## Errors

- Item errors that ask for a new sign-in are needs repair; institution errors are bank unavailable; rate limits and Plaid outages are try later; missing keys are not configured.
- A failed connection is not retried inside a run; the next run tries again.
- Plaid's raw errors, request ids, and error bodies are never returned or stored.

## Connection Budget

- Plaid's Trial plan allows ten Production Items for life, and removing one does not return it; on a paid plan every Item bills until removed.
- Repair never creates an Item. Connect says that it uses one, and disconnect says that it does not return one.
- A sign-in that looks like an existing connection is not exchanged without a yes.
- The token is saved before anything else is read, so a failed read never loses a finished sign-in.
- Mina keeps no count of Items; Plaid's dashboard shows it.
- Mina never discards provider configuration that it cannot read.

## Loading Operation

- The operation id is `plaid-transaction-loading`. Runtime registers it when Plaid is configured or in demo, and attaches the schedule only when `[plaid] load_schedule_utc` is set and the app profile runs schedules.
- Without the keys, or with provider configuration that cannot be read, the operation is not listed, a start is refused with the reason, and its status and runs are not found. In demo it is listed, and a start answers that it is unavailable there.
- A run follows the [loading order](import-semantics.md#loading), and its detail lists for each connection what was added, changed, deleted, left out and why, or why the connection was skipped, and how many links were proposed.
- A one-shot session loads from the stored reading position, as the server does.
