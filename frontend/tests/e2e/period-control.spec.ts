import { expect } from "@playwright/test";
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
  widgets: [
    {
      id: "review",
      kind: "period_control",
      area: "header",
      title: "Review window",
      config: { grain: "month", period_count: 12 },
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
  const previous = shiftLocalDate(today.slice(0, 7) + "-01", -1);
  const wallet = await createAccount(page, "Food wallet", "owned", "USD");
  const merchant = await createAccount(page, "Market", "flow");
  const category = await createCategory(page, "Food:Market", "expense");
  for (const [memo, initiated_date] of [
    ["costco this month", today],
    ["costco last month", previous],
    ["Farm stand", previous],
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
  const response = await page.request.put(`/api/pages/${review.id}`, {
    data: review,
  });
  expect(response.ok(), await response.text()).toBe(true);
});

test("Spending review shares a window and keeps the table search on reload", async ({
  page,
}) => {
  await page.goto(`/pages/${review.id}`);
  const charts = page.getByTestId("entity-overview-chart");
  const window = page.getByRole("group", { name: "Review window" });
  const current = page.getByText("costco this month", { exact: true });
  const previous = page.getByText("costco last month", { exact: true });
  const other = page.getByText("Farm stand", { exact: true });
  await expect(current).toBeVisible();
  await window
    .getByRole("slider", { name: "Final visible period" })
    .press("ArrowLeft");
  await expect(charts).toContainText(["11-period window", "11-period window"]);
  await expect(page).toHaveURL(/\/pages\/custom_spending_review$/);
  await expect(previous).toBeVisible();
  await expect(other).toBeVisible();
  await expect(current).toHaveCount(0);
  await page.getByRole("searchbox").fill("costco");
  await expect(page).toHaveURL(/[?&]q=costco(?:&|$)/);
  await expect(other).toBeHidden();
  await expect(previous).toBeVisible();
  await expect(current).toHaveCount(0);
  await expect(charts).toContainText(["11-period window", "11-period window"]);

  await page.reload();
  await expect(page.getByRole("searchbox")).toHaveValue("costco");
  await expect(current).toBeVisible();
  await expect(other).toBeHidden();
  await expect(charts).toContainText([
    /Monthly activity.*12-period window/s,
    /Monthly activity.*12-period window/s,
  ]);
  await window.getByRole("button", { name: "Year" }).click();
  await expect(charts).toContainText(["Yearly activity", "Yearly activity"]);
});
