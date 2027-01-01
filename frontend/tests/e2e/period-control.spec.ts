import { expect, type Page } from "@playwright/test";
import { test } from "@tests/e2e/test";
import {
  createAccount,
  createCategory,
  shiftLocalDate,
} from "@tests/e2e/transactions/support";

const review = {
  id: "custom_spending_review",
  title: "Spending review",
  header: {
    help: "Household flow, Food spend and Food transactions under one review window.",
  },
  primary_widget: "lines",
  variables: [
    {
      id: "review",
      kind: "period",
      label: "Review window",
      grain: "month",
      period_count: 3,
    },
    {
      id: "food",
      kind: "filter",
      label: "Food",
      over: "records",
      expression: 'category:"Food:*"',
    },
  ],
  widgets: [
    {
      id: "window",
      kind: "period_control",
      area: "header",
      title: "Review window",
      config: { variable: "review" },
    },
    {
      id: "spent",
      kind: "stat",
      title: "Food total",
      config: {
        label: "Net spend",
        measure: "net_spend",
        filter: "food",
        from: "$(review.first_day)",
        to: "$(review.last_day)",
      },
    },
    {
      id: "household",
      kind: "flow_report",
      title: "Household flow",
      reads: { period: "review" },
      config: {},
    },
    {
      id: "food",
      kind: "flow_report",
      title: "Food spend",
      reads: { period: "review" },
      config: { include_category_path: ["Food"], economic_intent: "expense" },
    },
    { id: "lines_row", kind: "controls", config: {} },
    {
      id: "lines",
      kind: "transactions",
      title: "Food transactions",
      controls: "lines_row",
      reads: { period: "review" },
      scope: {
        source: "fixed",
        entity_kind: "category",
        scope_kind: "group",
        path: "Food",
      },
      config: { form: "browse" },
    },
  ],
};

test.beforeEach(async ({ page }) => {
  const history = await page.request.get("/api/accounting-history/range");
  expect(history.ok(), await history.text()).toBe(true);
  const { end_date: today } = (await history.json()) as { end_date: string };
  const firstOfMonth = today.slice(0, 7) + "-01";
  const previous = shiftLocalDate(firstOfMonth, -1);
  const wallet = await createAccount(page, "Food wallet", "owned", "USD");
  const merchant = await createAccount(page, "Market", "flow");
  const category = await createCategory(page, "Food:Market", "expense");
  for (const [memo, initiated_date] of [
    ["costco this month", today],
    ["costco last month", previous],
    ["Farm stand", previous],
    ["Before the window", shiftLocalDate(firstOfMonth, -100)],
  ]) {
    const spend = await page.request.post("/api/transactions/spend", {
      data: {
        amount: "12.34",
        category_id: category.category_id,
        counterparty_account_id: merchant.account_id,
        currency: "USD",
        funding_account_id: wallet.account_id,
        initiated_date,
        memo,
      },
    });
    expect(spend.ok(), await spend.text()).toBe(true);
  }
});

const save = async (page: Page, definition: typeof review) => {
  const response = await page.request.put(`/api/pages/${definition.id}`, {
    data: definition,
  });
  expect(response.ok(), await response.text()).toBe(true);
};

test("Spending review shares a window and keeps the table search on reload", async ({
  page,
}) => {
  await save(page, review);
  await page.goto(`/pages/${review.id}`);
  const total = page.getByRole("region", { name: "Food total" });
  const charts = page.getByTestId("entity-overview-chart");
  const window = page.getByRole("group", { name: "Review window" });
  const current = page.getByText("costco this month", { exact: true });
  const previous = page.getByText("costco last month", { exact: true });
  const other = page.getByText("Farm stand", { exact: true });
  await expect(current).toBeVisible();
  await expect(total).toContainText("$37");
  await window
    .getByRole("slider", { name: "Final visible period" })
    .press("ArrowLeft");
  await expect(charts).toContainText(["2-period window", "2-period window"]);
  await expect(total).toContainText("$25");
  await expect(page).toHaveURL(/\/pages\/custom_spending_review$/);
  await expect(previous).toBeVisible();
  await expect(other).toBeVisible();
  await expect(current).toHaveCount(0);
  await page.getByRole("searchbox").fill("costco");
  await expect(page).toHaveURL(/[?&]q=costco(?:&|$)/);
  await expect(other).toBeHidden();
  await expect(previous).toBeVisible();
  await expect(current).toHaveCount(0);
  await expect(charts).toContainText(["2-period window", "2-period window"]);

  await page.reload();
  await expect(page.getByRole("searchbox")).toHaveValue("costco");
  await expect(current).toBeVisible();
  await expect(other).toBeHidden();
  await expect(total).toContainText("$37");
  await expect(charts).toContainText([
    /Monthly activity.*3-period window/s,
    /Monthly activity.*3-period window/s,
  ]);
  await current.click();
  const detail = page.getByTestId("transaction-detail-panel");
  await expect(detail).toBeVisible();
  await window.getByRole("button", { name: "Year" }).click();
  await expect(charts).toContainText(["Yearly activity", "Yearly activity"]);
  await expect(detail).toBeVisible();
});

test("A chart and a table load with a rolling period and no control", async ({
  page,
}) => {
  const id = "custom_rolling_review";
  await save(page, {
    ...review,
    id,
    widgets: review.widgets.filter(({ kind }) => kind !== "period_control"),
  });
  await page.goto(`/pages/${id}`);
  await expect(page.getByTestId("entity-overview-chart")).toContainText([
    "3-period window",
    "3-period window",
  ]);
  await expect(
    page.getByText("costco this month", { exact: true }),
  ).toBeVisible();
  await expect(
    page.getByText("Before the window", { exact: true }),
  ).toHaveCount(0);
});
