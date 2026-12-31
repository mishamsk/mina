import { expect, type Page } from "@playwright/test";
import { test } from "@tests/e2e/test";
import {
  type CategoryFixture,
  createSearchSpend,
  findByFqn,
  listFixtures,
} from "@tests/e2e/transactions/support";

const putPage = async (
  page: Page,
  definition: { readonly id: string; readonly [field: string]: unknown },
) => {
  const response = await page.request.put(`/api/pages/${definition.id}`, {
    data: definition,
  });
  expect(response.ok(), await response.text()).toBe(true);
};

const deletePage = async (page: Page, id: string) => {
  const response = await page.request.delete(`/api/pages/${id}`);
  expect(response.ok(), await response.text()).toBe(true);
};

test("a stored Overview replaces Mina's default until it is deleted", async ({
  page,
}) => {
  await putPage(page, {
    id: "overview",
    title: "Overview",
    widgets: [
      {
        id: "flow",
        kind: "flow_report",
        config: { anchor_date: "2026-05-31", period_count: 3 },
      },
    ],
  });

  await page.goto("/overview");
  await expect(
    page.getByRole("heading", { name: "Household net flow" }),
  ).toBeVisible();
  await expect(page.getByText(/^3-period window\b/)).toBeVisible();
  await page
    .getByRole("slider", { name: "First visible period" })
    .press("ArrowRight");
  await expect(page.getByText(/^2-period window\b/)).toBeVisible();
  await expect(page.getByRole("heading", { name: "Balances" })).toHaveCount(0);

  await deletePage(page, "overview");
  await page.reload();
  await expect(page.getByRole("heading", { name: "Balances" })).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Recent activity" }),
  ).toBeVisible();
});

test("an omitted page opens from the palette and keeps its missing navigation slot after deletion", async ({
  page,
}) => {
  const books = findByFqn(
    await listFixtures<CategoryFixture>(page, "/api/categories", "categories"),
    "Entertainment:Books",
  );
  const filter = `category:"Food:*" or category:#${books.category_id}`;
  await putPage(page, {
    id: "custom_e2e_review",
    title: "E2E Review",
    widgets: [
      {
        id: "flow",
        kind: "flow_report",
        width: "wide",
        config: { anchor_date: "2026-05-31", grain: "year" },
      },
      {
        id: "food",
        kind: "transactions",
        width: "narrow",
        config: { form: "preview", limit: 3, filter },
      },
    ],
  });

  await page.goto("/overview");
  await expect(
    page.getByRole("link", { name: "Transactions", exact: true }),
  ).toBeVisible();
  await expect(page.getByRole("link", { name: "E2E Review" })).toHaveCount(0);
  await page.getByRole("button", { name: "Command palette" }).click();
  await page.getByRole("option", { name: "E2E Review" }).click();

  await expect(page).toHaveURL(/\/pages\/custom_e2e_review$/);
  await expect(
    page.getByRole("heading", { name: "E2E Review", level: 1 }),
  ).toBeVisible();
  await expect(page.getByTestId("transactions-preview-scope")).toHaveText(
    'Newest 3 matching category:"Food:*" or category:"Entertainment:Books"',
  );
  await expect(page.getByTestId("overview-recent-activity-link")).toHaveCount(
    3,
  );
  const chart = page.getByTestId("entity-overview-chart");
  await expect(chart).toContainText("Yearly activity");
  await chart.getByRole("button", { name: "Month", exact: true }).click();
  await expect(chart).toContainText("May 26 · 12 mo");
  const end = chart.getByRole("slider", { name: "Final visible period" });
  await end.press("ArrowLeft");
  await expect(chart.getByText(/^11-period window\b/)).toBeVisible();
  await expect(end).toBeFocused();
  await page.keyboard.press("ArrowRight");
  await expect(chart.getByText(/^12-period window\b/)).toBeVisible();
  await expect(chart).toContainText("May 26 · 12 mo");
  await page.getByRole("link", { name: "View all" }).click();
  await expect(page).toHaveURL(
    (url) =>
      url.pathname === "/transactions" &&
      url.searchParams.get("filter") === filter,
  );
  await page.goBack();
  await expect(page).toHaveURL(/\/pages\/custom_e2e_review$/);

  await putPage(page, {
    id: "custom_remaining",
    title: "Remaining page",
    widgets: [{ id: "pulse", kind: "month_pulse", config: {} }],
  });
  const placement = await page.request.put("/api/shell/navigation", {
    data: {
      expected_revision: 1,
      value: {
        order: [
          { kind: "page", page_id: "custom_e2e_review" },
          { kind: "page", page_id: "custom_remaining" },
          { kind: "role", role: "transactions" },
        ],
        hidden: [],
        show_featured_balances: true,
      },
    },
  });
  expect(placement.ok(), await placement.text()).toBe(true);
  await deletePage(page, "custom_e2e_review");
  await page.reload();
  await expect(page.getByText("This page no longer exists.")).toBeVisible();
  const navigation = page.getByRole("navigation").filter({
    has: page.getByRole("link", { name: "Remaining page" }),
  });
  await expect(
    navigation.getByText("A page listed here no longer exists."),
  ).toBeVisible();
  await expect(navigation).toHaveText(
    /A page listed here no longer exists\.\s*Remaining page\s*Transactions/i,
  );
  await expect(page.getByRole("link", { name: "E2E Review" })).toHaveCount(0);
  await page.getByRole("link", { name: "Back to Overview" }).click();
  await expect(page).toHaveURL(/\/overview$/);
});

test("a widget warns in place when its saved path no longer resolves", async ({
  page,
}) => {
  await putPage(page, {
    id: "custom_e2e_food",
    title: "E2E Food",
    scope: {
      source: "fixed",
      entity_kind: "category",
      scope_kind: "group",
      path: "Food",
    },
    widgets: [
      { id: "balances", kind: "balances", width: "wide", config: {} },
      {
        id: "food",
        kind: "transactions",
        width: "narrow",
        config: { form: "preview", limit: 3, filter: 'category:"Food:*"' },
      },
      {
        id: "lunch",
        title: "Lunch",
        show_header: false,
        kind: "transactions",
        scope: { source: "shell" },
        config: { form: "preview", limit: 1, filter: 'not category:"Food:*"' },
      },
      {
        id: "dinner",
        kind: "transactions",
        scope: { source: "shell" },
        config: { form: "preview", limit: 1 },
      },
    ],
  });
  await page.goto("/pages/custom_e2e_food");
  await expect(
    page
      .locator('[data-widget-id="food"]')
      .getByTestId("overview-recent-activity-link"),
  ).toHaveCount(3);
  await page.getByRole("link", { name: "Overview", exact: true }).click();
  await expect(page).toHaveURL(/\/overview$/);
  const moved = await page.request.post("/api/categories/restructure", {
    data: { from_fqn: "Food", to_fqn: "E2E Meals" },
  });
  expect(moved.ok(), await moved.text()).toBe(true);

  await page.getByRole("button", { name: "Command palette" }).click();
  await page.getByRole("option", { name: "E2E Food" }).click();
  const preview = page
    .getByTestId("widget-with-notices")
    .filter({ has: page.getByRole("heading", { name: "Recent activity" }) });
  const warning = preview.getByTestId("widget-notices");
  await expect(warning).toBeVisible();
  await expect(warning).toHaveText(
    "“Recent activity” refers to the missing category group “Food”.",
  );
  await expect(
    page.getByText("This page refers to the missing category group “Food”.", {
      exact: true,
    }),
  ).toHaveCount(1);
  await expect(
    page.locator('[data-widget-id="lunch"]').getByTestId("widget-notices"),
  ).toHaveText(
    "“Lunch” refers to the missing category group “Food”. This condition can match every transaction.",
  );
  await expect(page.getByRole("heading", { name: "Balances" })).toBeVisible();
  await expect(page.getByTestId("overview-balance-row").first()).toBeVisible();
  const result = preview.getByText("No transactions match this filter.");
  await expect(result).toBeVisible();
  expect((await warning.boundingBox())!.y).toBeLessThan(
    (await result.boundingBox())!.y,
  );
});

test("a saved report shows exact cells and labeled series", async ({
  page,
}) => {
  const id = "custom_e2e_sql";
  await putPage(page, {
    id,
    title: "Reports",
    widgets: [
      {
        id: "totals",
        kind: "sql",
        config: {
          display: "table",
          query: "SELECT 1234567890.12345678 AS amount, 19.75 AS price",
        },
      },
      {
        id: "history",
        kind: "sql",
        config: {
          display: "trend",
          query:
            "SELECT DATE '2020-05-01', 1 AS Visits UNION ALL SELECT DATE '2020-06-01', 2.75",
        },
      },
    ],
  });
  await page.goto("/pages/" + id);
  await expect(
    page.getByRole("cell", { name: "19.75", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("cell", { name: "1,234,567,890.12345678" }),
  ).toBeVisible();
  const history = page.locator('[data-widget-id="history"]');
  const chart = history.getByRole("application");
  await expect(chart).toBeVisible();
  await expect(history.getByRole("heading")).toHaveCount(0);
  await expect(history.getByText("Visits")).toBeVisible();
  await chart.focus();
  const tooltip = history.getByRole("status").filter({ hasText: "Visits" });
  await expect(tooltip).toContainText("May 1, 2020");
  await page.keyboard.press("ArrowRight");
  await expect(tooltip).toContainText("Jun 1, 2020");
  await expect(tooltip).toContainText("2.75");
  await deletePage(page, id);
});

test("a saved report reads its columns in the formats its author chose", async ({
  page,
}) => {
  const id = "custom_e2e_formats";
  await putPage(page, {
    id,
    title: "Formats",
    widgets: [
      {
        id: "figures",
        kind: "sql",
        config: {
          display: "table",
          query:
            "SELECT 999950 AS spent, -1234.5 AS change, 12.44 AS percent, 19604.72 AS exact, DATE '2020-09-01' AS month",
          formats: {
            spent: "usd_compact",
            change: "usd_compact_signed",
            percent: "pct_signed",
            exact: "usd",
            month: "month",
          },
        },
      },
    ],
  });
  await page.goto("/pages/" + id);
  const cells = page.locator('[data-widget-id="figures"]').getByRole("cell");
  await expect(cells).toHaveText([
    /\$1\.0M$/,
    /−\$1\.2k$/,
    /\+12\.4%$/,
    /19,604\.72 \$$/,
    /Sep 2020$/,
  ]);
  await deletePage(page, id);
});

test("a saved bar chart names its series and carries a value on each bar", async ({
  page,
}) => {
  const id = "custom_e2e_bars";
  await putPage(page, {
    id,
    title: "Bars",
    widgets: [
      {
        id: "years",
        kind: "sql",
        config: {
          display: "bar",
          query:
            'SELECT 2025 AS "Year", 9800 AS "Recorded", 10800 AS "Restated" UNION ALL SELECT 2026, 18420.55, 0',
          chart: { light: ["Restated"] },
          formats: { Recorded: "usd", Restated: "usd" },
        },
      },
    ],
  });
  await page.goto("/pages/" + id);
  const years = page.locator('[data-widget-id="years"]');
  await expect(years.getByRole("listitem")).toHaveText([
    "Recorded",
    "Restated",
  ]);
  const chart = years.getByRole("application");
  for (const label of ["9.8k", "11k", "18k", "0", "2025", "$20k"]) {
    await expect(chart.getByText(label, { exact: true })).toBeVisible();
  }
  await chart.focus();
  await page.keyboard.press("ArrowRight");
  await expect(
    years.getByRole("status").filter({ hasText: "2026" }),
  ).toContainText("18,420.55 $");
  await deletePage(page, id);
});

test("a group card holds a chart above its note", async ({ page }) => {
  const id = "custom_e2e_group";
  await putPage(page, {
    id,
    title: "Travel",
    widgets: [
      { id: "travel", kind: "group", title: "Where it went", config: {} },
      {
        id: "years",
        kind: "sql",
        title: "By year",
        group: "travel",
        config: {
          display: "bar",
          query: 'SELECT 2025 AS "Year", 9800 AS "Spent"',
        },
      },
      { id: "after", kind: "markdown", config: { text: "Outside the card." } },
      {
        id: "note",
        kind: "markdown",
        group: "travel",
        config: { text: "Mostly flights." },
      },
    ],
  });
  await page.goto("/pages/" + id);
  const card = page.getByRole("region", { name: "Where it went" });
  await expect(
    card.getByRole("region", { name: "By year" }).getByRole("application"),
  ).toBeVisible();
  await expect(card).toContainText(/By year.*Mostly flights\.$/s);
  await expect(page.getByText("Outside the card.")).toBeVisible();
  await deletePage(page, id);
});

test("live text quotes page figures and names a failed one", async ({
  page,
}) => {
  const id = "custom_e2e_live_text";
  const reportOf = (sql: string) => ({
    id,
    title: "Travel",
    variables: [
      {
        id: "travel",
        kind: "query",
        label: "Travel figures",
        columns: { spent: "decimal", change: "decimal" },
        sql,
      },
      { id: "year", kind: "value", label: "Year", type: "text", value: "2025" },
    ],
    widgets: [
      {
        id: "spent",
        kind: "stat",
        width: "narrow",
        config: {
          label: "Travel in {{year}}",
          value: "{{travel.spent | usd_compact}}",
          captions: ["{{travel.change | pct_signed}} on the year before"],
        },
      },
      {
        id: "note",
        kind: "markdown",
        width: "wide",
        config: {
          live: true,
          text: "Travel cost **{{travel.spent | usd}}** in {{year}}.",
        },
      },
      {
        id: "years",
        kind: "sql",
        title: "Other report",
        config: { display: "table", query: 'SELECT 412 AS "Nights"' },
      },
    ],
  });
  await putPage(page, reportOf("SELECT 18420.55 AS spent, 12.4 AS change"));
  await page.goto("/pages/" + id);
  const main = page.getByRole("main");
  await expect(main).toContainText("Travel in 2025$18.4k+12.4% on the year");
  await expect(main).toContainText("Travel cost 18,420.55 $ in 2025.");

  await putPage(
    page,
    reportOf(
      "SELECT CAST(account AS DECIMAL(18, 2)) AS spent, 1 AS change FROM records LIMIT 1",
    ),
  );
  await page.reload();
  await expect(main).toContainText("Travel cost unavailable in 2025.");
  await expect(
    main.getByText("“Travel figures” could not be worked out."),
  ).toHaveCount(2);
  await expect(
    main.getByRole("region", { name: "Other report" }).getByRole("cell"),
  ).toContainText("412");
  await deletePage(page, id);
});

test("a big number follows an input control until Reset", async ({ page }) => {
  const id = "custom_e2e_input";
  await putPage(page, {
    id,
    title: "Projection",
    variables: [
      {
        id: "rate",
        kind: "value",
        label: "Growth, %",
        type: "decimal",
        value: "2.4",
      },
      {
        id: "next",
        kind: "query",
        label: "Next year",
        columns: { spent: "decimal" },
        sql: "SELECT CAST(1000 + 10 * CAST($rate AS DECIMAL(18, 8)) AS DECIMAL(18, 2)) AS spent",
      },
    ],
    widgets: [
      {
        id: "growth",
        kind: "input",
        width: "narrow",
        config: { variable: "rate" },
      },
      {
        id: "spent",
        kind: "stat",
        width: "wide",
        config: { label: "Next year", value: "{{next.spent | usd}}" },
      },
    ],
  });
  await page.goto("/pages/" + id);
  const main = page.getByRole("main");
  await expect(main).toContainText("1,024.00 $");
  const field = main.getByLabel("Growth, %");
  await field.fill("three");
  await field.press("Enter");
  await expect(field).toHaveAccessibleDescription("Enter a number.");
  await field.fill("3");
  await field.press("Enter");
  await expect(main).toContainText("1,030.00 $");
  await main.getByRole("button", { name: "Reset" }).click();
  await expect(main).toContainText("1,024.00 $");
  await expect(field).toHaveValue("2.4");
  await deletePage(page, id);
});

test("a transaction list follows a filter variable of its page", async ({
  page,
}) => {
  const id = "custom_e2e_named_filter";
  const listOf = (config: object) => ({
    id,
    title: "Meals",
    variables: [
      {
        id: "food",
        kind: "value",
        label: "Food",
        type: "text",
        value: "Food",
      },
      {
        id: "meals",
        kind: "filter",
        label: "Meals",
        expression: "category:$(food) and initiated<=$(today)",
      },
    ],
    widgets: [
      {
        id: "list",
        kind: "transactions",
        config: { form: "preview", limit: 3, style: "table", ...config },
      },
    ],
  });
  await putPage(page, listOf({ filter: 'category:"Food:*"' }));
  await page.goto("/pages/" + id);
  const list = page.getByRole("region", { name: "Recent activity" });
  const rows = list.getByRole("row");
  await expect(rows).toHaveCount(4);
  await expect(list.getByRole("link", { name: "View all" })).toBeVisible();
  const written = await rows.allTextContents();

  await putPage(page, listOf({ filter: "$(meals)" }));
  await page.reload();
  await expect(list).toContainText(
    "Newest 3 matching category:$(food) and initiated<=$(today)",
  );
  await expect(rows).toHaveText(written);
  await expect(list.getByRole("link", { name: "View all" })).toBeHidden();
  await deletePage(page, id);
});

test("a saved report reads its page's variables and follows a change to one", async ({
  page,
}) => {
  const id = "custom_e2e_variables";
  const reportOf = (group: string) => ({
    id,
    title: "Report",
    variables: [
      {
        id: "spend",
        kind: "query",
        label: "Spend",
        columns: { total: "decimal", since: "date" },
        sql: "SELECT sum(net_spend) AS total, $since AS since FROM records JOIN picked USING (record_id)",
      },
      {
        id: "picked",
        kind: "filter",
        label: "Picked",
        over: "records",
        expression: "category:$(groups) and initiated>=$(since)",
      },
      {
        id: "groups",
        kind: "list",
        label: "Groups",
        type: "text",
        values: [group],
      },
      {
        id: "since",
        kind: "value",
        label: "Since",
        type: "date",
        value: "2020-05-01",
      },
    ],
    widgets: [
      {
        id: "report",
        kind: "sql",
        config: {
          display: "table",
          query:
            'SELECT (SELECT name FROM unnest($groups) AS t(name)) AS "Group", since AS "Since", total > 0 AS "Spent" FROM spend',
        },
      },
    ],
  });
  await putPage(page, reportOf("Food"));
  await page.goto("/pages/" + id);
  const report = page.locator('[data-widget-id="report"]');
  await expect(report.getByRole("cell", { name: "Food" })).toBeVisible();
  await expect(report.getByRole("cell", { name: "May 1, 2020" })).toBeVisible();
  await expect(report.getByRole("cell", { name: "true" })).toBeVisible();

  await page.getByRole("link", { name: "Overview", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Overview", level: 1 }),
  ).toBeVisible();
  await putPage(page, reportOf("Housing"));
  await page.goBack();
  await expect(report.getByRole("cell", { name: "Housing" })).toBeVisible();
  await deletePage(page, id);
});

test("Enter from palette search focuses the chosen page heading", async ({
  page,
}) => {
  await putPage(page, {
    id: "custom_review",
    title: "Monthly review",
    widgets: [{ id: "funds", kind: "balances", config: {} }],
  });
  await page.goto("/members");
  await page.getByRole("button", { name: "Command palette" }).click();
  await page.getByRole("combobox", { name: "Command search" }).fill("monthly");
  await expect(
    page.getByRole("option", { name: "Monthly review" }),
  ).toBeVisible();
  await page.keyboard.press("Enter");
  await expect(
    page.getByRole("heading", { level: 1, name: "Monthly review" }),
  ).toBeFocused();
});

test("Tab selects the full page title that Enter opens", async ({ page }) => {
  const title =
    "Annual household cash flow and spending review for the year ending in May";
  for (const suffix of ["actual", "planned"]) {
    await putPage(page, {
      id: "custom_" + suffix,
      title: title + " — " + suffix,
      widgets: [{ id: "funds", kind: "balances", config: {} }],
    });
  }
  await page.goto("/overview");
  await page.getByRole("button", { name: "Command palette" }).click();
  await page.getByRole("combobox", { name: "Command search" }).fill("annual");
  await page.keyboard.press("Tab");
  await page.keyboard.press("Tab");
  const planned = page.getByRole("option", { name: /planned/ });
  await expect(planned).toBeFocused();
  await expect(planned).toHaveAttribute("aria-selected", "true");
  const disclosure = page.getByTestId("command-palette-page-title");
  await expect(disclosure).toHaveText(title + " — planned");
  await expect(disclosure).toBeInViewport({ ratio: 1 });
  await disclosure.click();
  await expect(planned).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/\/pages\/custom_planned$/);
});

test("search regains focus when a long title stops scrolling", async ({
  page,
}) => {
  await putPage(page, {
    id: "custom_monthly",
    title: "Monthly " + "household planning ".repeat(20) + "report",
    widgets: [{ id: "funds", kind: "balances", config: {} }],
  });
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/members");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await page.keyboard.press("Control+k");
  const search = page.getByRole("combobox", { name: "Command search" });
  await search.fill("Monthly");
  const title = page.getByTestId("command-palette-page-title");
  await expect(title).toHaveAttribute("tabindex", "0");
  await page.keyboard.press("Shift+Tab");
  await expect(title).toBeFocused();
  await page.setViewportSize({ width: 1440, height: 900 });
  await expect(search).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(search).toBeHidden();
});

test("direct custom page entry closes onto the page heading", async ({
  page,
}) => {
  await putPage(page, {
    id: "custom_review",
    title: "Review",
    widgets: [{ id: "funds", kind: "balances", config: {} }],
  });
  await page.goto("/pages/custom_review?entry=new");
  await expect(
    page.getByRole("dialog", { name: "Transaction editor" }),
  ).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(
    page.getByRole("heading", { level: 1, name: "Review" }),
  ).toBeFocused();
});

test("a custom page fixes its scope for one preview while another fixes its own", async ({
  page,
}) => {
  await putPage(page, {
    id: "custom_e2e_trips",
    title: "E2E Trips",
    header: { entity_title: true },
    scope: {
      source: "fixed",
      entity_kind: "tag",
      scope_kind: "group",
      path: "Trips",
    },
    widgets: [
      {
        id: "trips",
        kind: "transactions",
        width: "wide",
        scope: { source: "shell" },
        config: { form: "preview", limit: 3 },
      },
      {
        id: "food",
        kind: "transactions",
        width: "narrow",
        scope: {
          source: "fixed",
          entity_kind: "category",
          scope_kind: "group",
          path: "Food",
        },
        config: { form: "preview", limit: 2 },
      },
    ],
  });

  await page.goto("/pages/custom_e2e_trips");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Trips");
  const previews = page.getByRole("region", { name: "Recent activity" });
  const trips = previews.filter({ hasText: "Newest 3 for tag group Trips" });
  const food = previews.filter({
    hasText: "Newest 2 for category group Food",
  });
  await expect(trips.getByTestId("overview-recent-activity-link")).toHaveText([
    /Tokyo transit card/,
    /Tokyo transit card/,
    /Lisbon cafe/,
  ]);
  await expect(food.getByTestId("overview-recent-activity-link")).toHaveCount(
    2,
  );
  await food.getByRole("link", { name: "View all" }).click();
  await expect(page).toHaveURL(
    (url) =>
      url.pathname === "/transactions" &&
      url.searchParams.get("filter") === 'category:"Food:*"',
  );
});

test("links out of a bound table keep its memo search quoted", async ({
  page,
}, testInfo) => {
  const memo = `#7 ticket ${testInfo.project.name}${Date.now()}`;
  await createSearchSpend(page, memo);
  await putPage(page, {
    id: "custom_e2e_ticket",
    title: "E2E Ticket",
    widgets: [
      {
        id: "ticket",
        kind: "transactions",
        scope: {
          source: "fixed",
          entity_kind: "category",
          scope_kind: "group",
          path: "Entertainment",
        },
        config: {
          form: "preview",
          limit: 3,
          style: "table",
          filter: `memo:"${memo}"`,
        },
      },
    ],
  });
  await page.goto("/pages/custom_e2e_ticket");
  const preview = page.getByRole("region", { name: "Recent activity" });
  const row = page.getByRole("row").filter({ hasText: memo });
  await expect(row).toBeVisible();

  await preview.getByRole("link", { name: "View all" }).click();
  await expect(page).toHaveURL(
    (url) =>
      url.pathname === "/transactions" &&
      url.searchParams.get("filter") ===
        `(memo:"${memo}" and category:"Entertainment:*")`,
  );
  await expect(row).toBeVisible();

  await page.goBack();
  await preview.getByRole("button", { name: "Filter by Books" }).click();
  await expect(page).toHaveURL(
    (url) =>
      url.pathname === "/transactions" &&
      (url.searchParams.get("filter") ?? "").includes(`memo:"${memo}"`),
  );
  await expect(row).toBeVisible();
});

test("a custom page reads its scope from the page address", async ({
  page,
}) => {
  await putPage(page, {
    id: "custom_e2e_trip",
    title: "E2E Trip",
    scope: { source: "url", entity_kind: "tag", scope_kind: "group" },
    widgets: [
      {
        id: "trip",
        kind: "transactions",
        width: "wide",
        scope: { source: "shell" },
        config: { form: "preview", limit: 3 },
      },
      { id: "balances", kind: "balances", width: "narrow", config: {} },
    ],
  });

  await page.goto("/pages/custom_e2e_trip?prefix=Trips");
  await expect(page.getByTestId("transactions-preview-scope")).toHaveText(
    "Newest 3 for tag group Trips",
  );
  await expect(page.getByTestId("overview-recent-activity-link")).toHaveText([
    /Tokyo transit card/,
    /Tokyo transit card/,
    /Lisbon cafe/,
  ]);

  await page.goto("/pages/custom_e2e_trip");
  await expect(page.getByTestId("missing-scope-notice")).toHaveText(
    "This widget needs a tag group.",
  );
  await expect(page.getByTestId("overview-recent-activity-link")).toHaveCount(
    0,
  );
  await expect(page.getByTestId("overview-balance-row").first()).toBeVisible();
});

test("a custom page header action opens the transaction editor", async ({
  page,
}) => {
  await putPage(page, {
    id: "custom_e2e_desk",
    title: "E2E Desk",
    header: {
      action: { label: "Record spend", target: { editor: "transaction" } },
    },
    widgets: [{ id: "funds", kind: "balances", config: {} }],
  });
  await page.goto("/pages/custom_e2e_desk");
  const launcher = page
    .locator("header")
    .getByRole("button", { name: "Record spend" });
  await launcher.click();
  const editor = page.getByRole("dialog", { name: "Transaction editor" });
  await expect(editor).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(editor).toHaveCount(0);
  await expect(launcher).toBeFocused();
});

const mapAccountPage = async (page: Page) => {
  const id = "custom_checking";
  const original = await page.request.get("/api/pages/account?view=default");
  expect(original.ok(), await original.text()).toBe(true);
  const { definition } = (await original.json()) as {
    definition: { header: object };
  };
  await putPage(page, {
    ...definition,
    id,
    header: { ...definition.header, eyebrow: "Household accounts" },
  });
  const roles = await page.request.put("/api/shell/page-roles", {
    data: { expected_revision: 1, value: { account: id } },
  });
  expect(roles.ok(), await roles.text()).toBe(true);
  const { revision } = (await roles.json()) as { revision: number };
  return async () => {
    const reset = await page.request.delete("/api/shell/page-roles", {
      params: { expected_revision: revision },
    });
    expect(reset.ok(), await reset.text()).toBe(true);
    await deletePage(page, id);
  };
};

test("an account link opens the household page for that account", async ({
  page,
}) => {
  const cleanup = await mapAccountPage(page);
  try {
    await page.goto("/accounts");
    await page
      .getByRole("link", { name: "bank:Chase:joint_checking", exact: true })
      .click();
    await expect(page).toHaveURL(/\/accounts\/\d+$/);
    await expect(
      page.getByText("Household accounts", { exact: true }),
    ).toBeVisible();
    await expect(page.getByRole("heading", { level: 1 })).toContainText(
      "joint_checking",
    );
    await expect(page.getByTestId("account-header")).toContainText(
      "joint_checking",
    );
    await expect(
      page.getByTestId("account-register-row").first(),
    ).toBeVisible();
  } finally {
    await cleanup();
  }
});

const mapTransactionsToOverview = async (page: Page) => {
  const original = await page.request.get("/api/pages/overview?view=default");
  expect(original.ok(), await original.text()).toBe(true);
  const { definition } = (await original.json()) as {
    definition: { id: string; widgets: readonly object[] };
  };
  await putPage(page, {
    ...definition,
    primary_widget: "all",
    widgets: [
      ...definition.widgets,
      { id: "all", kind: "transactions", config: { form: "full" } },
    ],
  });
  const roles = await page.request.put("/api/shell/page-roles", {
    data: { expected_revision: 1, value: { transactions: "overview" } },
  });
  expect(roles.ok(), await roles.text()).toBe(true);
  const { revision } = (await roles.json()) as { revision: number };
  return async () => {
    const reset = await page.request.delete("/api/shell/page-roles", {
      params: { expected_revision: revision },
    });
    expect(reset.ok(), await reset.text()).toBe(true);
    await deletePage(page, "overview");
  };
};

test("Overview holding the full browser serves the transaction jumps", async ({
  page,
}) => {
  const cleanup = await mapTransactionsToOverview(page);
  try {
    const memo = `Overview browser ${Date.now()}`;
    // Expected transactions up to today would fill the first page above an older one.
    const today = new Date().toISOString().slice(0, 10);
    await createSearchSpend(page, memo, "12.34", undefined, today);
    await page.goto("/categories");
    await page.getByRole("button", { name: "Command palette" }).click();
    await page
      .getByRole("combobox", { name: "Command search" })
      .fill(`'${memo}`);
    await page.getByRole("option").filter({ hasText: memo }).click();

    await expect(page).toHaveURL(/\/transactions\?/);
    await expect(
      page.getByRole("heading", { name: "Overview", level: 1 }),
    ).toBeVisible();
    const detail = page.getByTestId("transaction-detail-panel");
    await expect(detail).toContainText(memo);
    await detail
      .getByRole("button", { name: "Close transaction detail" })
      .click();
    await expect(detail).toBeHidden();

    const browser = page.locator('[data-widget-id="all"]');
    const total = browser.getByText(/Page 1 of \d+/);
    const fullList = await total.innerText();
    const row = browser.getByRole("row").filter({ hasText: memo });
    await row.getByRole("button", { name: "Filter by Books" }).click();
    const caption = browser.getByTestId("transactions-caption");
    await expect(caption).toHaveText(
      'Transactions matching category:"Entertainment:Books"',
    );
    await browser.getByRole("button", { name: "Reset list" }).click();
    await expect(caption).toBeHidden();
    await expect(
      browser.getByRole("button", { name: "Reset list" }),
    ).toBeHidden();
    await expect(total).toHaveText(fullList);

    await browser.getByRole("button", { name: "Edit mode" }).click();
    await row.getByRole("checkbox").click();
    await browser.getByRole("button", { name: "Pending", exact: true }).click();
    await expect(row.getByRole("img", { name: "Pending" })).toBeVisible();
    await browser.getByRole("button", { name: "Done", exact: true }).click();
    await expect(
      browser.getByRole("button", { name: "Edit mode" }),
    ).toBeVisible();
    await expect(row.getByRole("img", { name: "Pending" })).toBeVisible();
  } finally {
    await cleanup();
  }
});
