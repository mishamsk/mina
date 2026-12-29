import { expect, type Page } from "@playwright/test";
import { test } from "@tests/e2e/test";

interface AccountFixture {
  readonly account_id: number;
}

interface CategoryFixture {
  readonly category_id: number;
}

interface TransactionFixture {
  readonly display_title: string;
  readonly transaction_id: number;
}

const createAccount = async (
  page: Page,
  fqn: string,
  accountType: "flow" | "owned" | "party",
): Promise<AccountFixture> => {
  const response = await page.request.post("/api/accounts", {
    data: {
      account_type: accountType,
      currency: "USD",
      fqn,
      is_hidden: false,
    },
  });
  expect(response.ok(), await response.text()).toBe(true);
  return (await response.json()) as AccountFixture;
};

const createCreditLimit = async (
  page: Page,
  account: AccountFixture,
): Promise<void> => {
  const response = await page.request.post(
    `/api/accounts/${account.account_id}/credit-limit-history`,
    {
      data: {
        credit_limit: "4321.00",
        effective_date: "2026-05-01",
      },
    },
  );
  expect(response.ok(), await response.text()).toBe(true);
};

const createCategory = async (
  page: Page,
  fqn: string,
): Promise<CategoryFixture> => {
  const response = await page.request.post("/api/categories", {
    data: {
      economic_intent: "expense",
      fqn,
      is_hidden: false,
    },
  });
  expect(response.ok(), await response.text()).toBe(true);
  return (await response.json()) as CategoryFixture;
};

const createMultiPartSpend = async (
  page: Page,
  {
    category,
    friendAccount,
    fundingAccount,
    memo,
    merchantAccount,
  }: {
    readonly category: CategoryFixture;
    readonly friendAccount: AccountFixture;
    readonly fundingAccount: AccountFixture;
    readonly memo: string;
    readonly merchantAccount: AccountFixture;
  },
): Promise<TransactionFixture> => {
  const response = await page.request.post("/api/transactions", {
    data: {
      initiated_date: "2026-05-31",
      records: [
        {
          account_id: fundingAccount.account_id,
          amount: "-72.00",
          category_id: null,
          currency: "USD",
          memo,
          reconciliation_status: "unreconciled",
          settlement: { status: "posted" },
          source: "manual",
        },
        {
          account_id: merchantAccount.account_id,
          amount: "54.00",
          category_id: category.category_id,
          currency: "USD",
          memo,
          reconciliation_status: "unreconciled",
          settlement: null,
          source: "manual",
        },
        {
          account_id: friendAccount.account_id,
          amount: "18.00",
          category_id: null,
          currency: "USD",
          memo,
          reconciliation_status: "unreconciled",
          settlement: { status: "posted" },
          source: "manual",
        },
      ],
    },
  });
  expect(response.ok(), await response.text()).toBe(true);
  return (await response.json()) as TransactionFixture;
};

test("overview changes the household flow report to yearly activity", async ({
  page,
  browserName,
}) => {
  await page.goto("/overview");

  const heading = page.getByRole("heading", { level: 1, name: "Overview" });
  await expect(heading).toBeFocused();
  await expect(heading).toHaveCSS("outline-style", "none");
  await page.keyboard.press(browserName === "webkit" ? "Alt+Tab" : "Tab");
  const focusedControl = page.locator(":focus");
  await expect(focusedControl).toHaveRole("button");
  await expect(focusedControl).toHaveCSS("outline-style", "solid");
  await expect(focusedControl).toHaveCSS("outline-width", "2px");
  await expect(focusedControl).toHaveCSS("outline-offset", "2px");

  const chart = page.getByTestId("entity-overview-chart");
  const grain = page.getByTestId("flow-grain-select");
  const month = grain.getByRole("button", { exact: true, name: "Month" });
  const year = grain.getByRole("button", { exact: true, name: "Year" });
  await expect(chart).toBeVisible();
  await expect(month).toHaveAttribute("aria-pressed", "true");

  await year.click();

  await expect(year).toHaveAttribute("aria-pressed", "true");
  await expect(chart).toContainText("Yearly activity");
});

test("overview balance opens the account standing", async ({ page }) => {
  const account = await createAccount(
    page,
    "e2e-overview:Chase:Sapphire",
    "owned",
  );
  await createCreditLimit(page, account);

  await page.goto("/overview");

  const balanceGroup = page.getByTestId("overview-balance-group").filter({
    has: page.getByRole("link", { exact: true, name: "e2e-overview" }),
  });
  const balanceRow = balanceGroup.getByTestId("overview-balance-row");
  const accountLink = balanceRow.getByRole("link", {
    exact: true,
    name: "Chase:Sapphire",
  });
  await expect(accountLink).toBeVisible();
  await expect(accountLink).toHaveText("Chase:Sapphire");
  await expect(balanceRow.getByText("Remaining credit")).toBeVisible();
  await expect(balanceRow.getByTestId("amount-chip")).toHaveText("4,321.00 $");

  await accountLink.click();

  await expect(page).toHaveURL(new RegExp(`/accounts/${account.account_id}$`));
  await expect(
    page.getByRole("heading", {
      exact: true,
      level: 1,
      name: "Chase:Sapphire",
    }),
  ).toBeVisible();
});

test("overview recent activity opens transaction detail", async ({ page }) => {
  const fundingAccount = await createAccount(
    page,
    "e2e-recent:Everyday:Wallet",
    "owned",
  );
  const merchantAccount = await createAccount(
    page,
    "e2e-recent:Powells:Books",
    "flow",
  );
  const friendAccount = await createAccount(
    page,
    "e2e-recent:Friends:Jordan",
    "party",
  );
  const category = await createCategory(page, "E2E:Overview:Books");
  const memo = "E2E overview recent activity";
  const transaction = await createMultiPartSpend(page, {
    category,
    friendAccount,
    fundingAccount,
    memo,
    merchantAccount,
  });

  await page.goto("/overview");

  const recentLink = page
    .getByTestId("overview-recent-activity-link")
    .filter({ hasText: memo });
  await expect(
    recentLink.getByText(transaction.display_title, { exact: true }),
  ).toBeVisible();
  await expect(recentLink.getByText(memo, { exact: true })).toBeVisible();

  await page.setViewportSize({ width: 480, height: 844 });
  await expect(recentLink).toBeVisible();
  await expect(recentLink.getByTestId("amount-chip")).toHaveText("-54.00 $");
  await expect(recentLink.getByTestId("more-parts-indicator")).toHaveText("+");
  await expect(
    recentLink.evaluate((row) => row.scrollWidth <= row.clientWidth),
  ).resolves.toBe(true);

  await recentLink.click();

  await expect(page).toHaveURL(
    new RegExp(`/transactions\\?transaction=${transaction.transaction_id}$`),
  );
  const detail = page.getByRole("dialog", { name: transaction.display_title });
  await expect(detail).toBeVisible();
  await expect(
    detail.getByRole("heading", {
      exact: true,
      name: transaction.display_title,
    }),
  ).toBeVisible();
  await expect(
    detail.getByTestId("transaction-detail-summary-memo"),
  ).toHaveText(memo);
});

test("overview switches the household flow report to real dollars and back", async ({
  page,
}) => {
  const caption =
    "2026-04 dollars · CPI-U U.S. city average · CPI 2025-05 through 2026-04";
  await page.goto("/overview");

  const chart = page.getByTestId("entity-overview-chart");
  const dollars = chart.getByRole("group", { name: "Dollars" });
  const nominal = dollars.getByRole("button", { exact: true, name: "Nominal" });
  const real = dollars.getByRole("button", { exact: true, name: "Real" });
  await expect(nominal).toHaveAttribute("aria-pressed", "true");
  const details = chart.getByRole("button", { name: "Report details" });
  await expect(details).toHaveCount(0);

  await expect(real).toBeEnabled();
  await real.click();

  await expect(real).toHaveAttribute("aria-pressed", "true");
  await expect(details).toHaveAccessibleDescription("Real dollars");
  await details.hover();
  await expect(page.getByRole("dialog", { name: "Report details" })).toHaveText(
    caption,
  );

  await nominal.click();

  await expect(nominal).toHaveAttribute("aria-pressed", "true");
  await expect(details).toHaveCount(0);

  await page.goto("/categories/group?prefix=Food");
  await expect(
    page
      .getByTestId("entity-overview-chart")
      .getByRole("group", { name: "Dollars" })
      .getByRole("button", { exact: true, name: "Real" }),
  ).toBeEnabled();
});

test("overview explains why real dollars are unavailable without an index", async ({
  page,
}) => {
  const section = await page.request.get(
    "/api/household-config/inflation-index",
  );
  expect(section.ok(), await section.text()).toBe(true);
  const { revision } = (await section.json()) as { readonly revision: number };
  const replaced = await page.request.put(
    "/api/household-config/inflation-index",
    { data: { expected_revision: revision, value: {} } },
  );
  expect(replaced.ok(), await replaced.text()).toBe(true);

  await page.goto("/overview");

  const real = page
    .getByTestId("entity-overview-chart")
    .getByRole("group", { name: "Dollars" })
    .getByRole("button", { exact: true, name: "Real" });
  const hint =
    "Real is unavailable because no CPI geography is chosen; choose one with the CLI or MCP.";
  await expect(real).toBeDisabled();
  await expect(real).toHaveAccessibleDescription(hint);

  await page
    .getByTestId("flow-inflation-select")
    .locator("[data-slot='tooltip-trigger']")
    .hover();
  await expect(page.getByRole("tooltip")).toHaveText(hint);
});

test("a selected report keeps its cards while filtering the chart and restores the saved selection on reload", async ({
  page,
}) => {
  const categories = await page.request.get("/api/categories?q=Utilities");
  expect(categories.ok(), await categories.text()).toBe(true);
  const { categories: rows } = (await categories.json()) as {
    categories: (CategoryFixture & { fqn: string })[];
  };
  const utilities = rows.find(
    (row) => row.fqn === "Housing:Utilities",
  )!.category_id;
  const tag = async (fqn: string) => {
    const response = await page.request.post("/api/tags", { data: { fqn } });
    expect(response.ok(), await response.text()).toBe(true);
    return ((await response.json()) as { tag_id: number }).tag_id;
  };
  const housing = await tag("Housing");
  await tag("Food, Home & Travel");
  const work = await tag("Trips:Work");
  const checking = await createAccount(page, "Report:Checking", "owned");
  const merchant = await createAccount(page, "Report:Plumber", "flow");
  const repair = await createCategory(page, "Housing:Repair");
  const spend = await page.request.post("/api/transactions", {
    data: {
      initiated_date: "2026-05-15",
      records: [
        {
          account_id: checking.account_id,
          amount: "-42",
          currency: "USD",
          source: "manual",
          settlement: { status: "posted" },
          tag_ids: [housing],
          reconciliation_status: "unreconciled",
        },
        {
          account_id: merchant.account_id,
          amount: "42",
          category_id: repair.category_id,
          currency: "USD",
          source: "manual",
          settlement: null,
          reconciliation_status: "unreconciled",
        },
      ],
    },
  });
  expect(spend.ok(), await spend.text()).toBe(true);
  const saved = await page.request.put("/api/pages/overview", {
    data: {
      id: "overview",
      title: "Overview",
      widgets: [
        {
          id: "flow",
          kind: "flow_report",
          config: {
            anchor_date: "2026-05-31",
            economic_intent: "expense",
            include_category_path: ["Housing"],
            exclude_category_id: [utilities],
            include_tag_path: ["Housing", "Food, Home & Travel"],
            exclude_tag_id: [work],
          },
        },
      ],
    },
  });
  expect(saved.ok(), await saved.text()).toBe(true);
  await page.goto("/overview");
  const report = page.getByTestId("overview-flow-report");
  await expect(
    report.getByRole("heading", { exact: true, name: "Net spend" }),
  ).toBeVisible();
  const indicator = report.getByRole("button", { name: "Report details" });
  await expect(indicator).toHaveAccessibleDescription("Custom selection");
  const selection = page.getByRole("dialog", { name: "Report details" });
  await indicator.hover();
  await expect(selection).toContainText("Net spend · Expenses only");
  await page.mouse.move(0, 0);
  await expect(selection).toBeHidden();
  await indicator.hover();
  await expect(selection).toBeVisible();
  await indicator.press("Enter");
  await expect(selection).toBeFocused();
  await expect(
    selection.getByRole("list", { name: "Included Categories" }),
  ).toHaveText("Housing:* (entire group)");
  await expect(
    selection.getByRole("list", { name: "Excluded Categories" }),
  ).toHaveText("Housing:Utilities");
  await expect(
    selection
      .getByRole("list", { name: "Included Tags" })
      .getByRole("listitem"),
  ).toHaveText([
    "Housing:* (entire group)",
    "Food, Home & Travel:* (entire group)",
  ]);
  await expect(
    selection.getByRole("list", { name: "Excluded Tags" }),
  ).toHaveText("Trips:Work");
  await page.keyboard.press("Escape");
  await expect(selection).toBeHidden();
  await expect(indicator).toBeFocused();
  await expect(report).toContainText("1 of 1 contributors included");
  const cards = report.getByTestId("entity-overview-top-line");
  const original = await cards.innerText();
  await report.getByRole("button", { name: "None", exact: true }).click();
  await expect(report).toContainText("0 of 1 contributors included");
  await expect(cards).toHaveText(original, { useInnerText: true });
  await page.reload();
  await expect(report).toContainText("1 of 1 contributors included");
  await expect(report.getByRole("link", { name: /Repair/ })).toBeVisible();
});
