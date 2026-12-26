# frontend/src/features/command-palette

## Purpose

- Owns the global command palette's navigation, actions, ranked entity discovery, and bounded transaction search.

## Implicit Contracts

- Page commands share [destination resolution](../app-shell/PACKAGE.md) with the menu and sort by Unicode case-folded label then destination identity. A clipped selected page title uses the reserved ribbon space below the frame. Search regains focus when resizing removes the focused title’s tab stop. Keyboard selection follows command identity as results arrive. Group identity includes the complete FQN. Pointer presses leave selection alone until click activation. Hidden and unusable destinations are excluded before matching. Status and Settings remain available without shell data.

- Account leaf and group commands resolve their role address or filtered Transactions from the activating event. Their active-row ribbon keeps both action clauses constant across modifier changes, describes only the combobox, and disappears for commands without an alternate action or transaction search.
- Row interaction, content, and ribbon behavior follow [Command Palette](../../../../docs/webui-design.md#command-palette). Command rows keep a 40px height with a 4px gap; transaction rows reserve 96px.

- Every action runs with the control the palette opened from, so the overlay it opens returns there. A transaction result that stays on the page instance hands that opener to the detail it opens. The compact Navigation content closes before the palette opens, so its trigger is the control. The open palette suppresses `?`; its command hints stay in the palette without contributing a help group.

- Navigation targets matching the current pathname and search close the palette without navigating or leaving Edit mode, and restore opener focus. Another address on the page instance leaves focus on the primary widget, and one that leaves the page restores nothing. Returning to the same bare path commits with palette closure so the previous query’s controls cannot take input.

- Keyboard hints use the shared Kbd primitive and do not affect command matching; all six entry commands advertise their tab-specific `n` chords, while template commands have no shortcut hints.

- Transaction search includes Active, Expected, and Cancelled results; remains read-only; uses server-derived display titles with current account FQNs in tooltip and accessible context; falls back to unenriched results when lookup loading fails; follows the transaction browser's initiated-date-descending default order; and opens results by adding the primary selection to the remembered Transactions search, which is the live list's own parameters at the Transactions address.
- Non-transaction queries compose Account, Category, Tag, Member, and Transaction Template `navigation` searches with a live viewport-derived bound; the palette preserves each backend sequence, truncates the four navigable entity groups in surface order without rescoring, and resolves ranked template leaf IDs through an exact current read before application.
- Frame sizing always reserves 6rem within the 84svh stack budget for the wrapped ribbon; ribbon visibility must not change the results viewport or its search limit.
- Account, Category, and Tag leaves and implicit groups navigate through canonical routes; query generation prevents stale responses from replacing current results, and delayed template reads cannot supersede a later palette cycle, activation, navigation, or transaction-entry launch or surface an obsolete failure, while static commands and actions retain local command matching.
- The palette search input opts out of browser value-history suggestions so only Mina-owned command and search results are offered.

## Boundaries

- Owns: palette interaction, result presentation, and command dispatch.
- Does not own: entity ranking or eligibility, route state, transaction persistence, REST contracts, or shared ledger presentation semantics.
