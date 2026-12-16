import { expect, type Page, test } from "@playwright/test";
import { createTestBackend } from "@tests/e2e/backend-lifecycle";

const spendTotal = (page: Page) =>
  page
    .getByTestId("overview-pulse-tile")
    .filter({ hasText: "Spend" })
    .getByTestId("approximate-base-amount");
const signIn = async (
  page: Page,
  backend: Awaited<ReturnType<typeof createTestBackend>>,
) => {
  await page.getByLabel("Email").fill(backend.authentication!.email);
  await page.getByLabel("Password").fill(backend.authentication!.password);
  await page.getByRole("button", { name: "Enter Mina" }).click();
};

test("a single click submits when an empty setup field loses focus on narrow screens", async ({
  page,
}) => {
  const backend = await createTestBackend({ fresh: true });
  try {
    await page.goto(backend.baseURL);
    const submit = page.getByRole("button", { name: "Initialize household" });
    for (const [width, label, value] of [
      [540, "Base currency", "USD"],
      [360, "Inflation country", "US"],
    ] as const) {
      await page.setViewportSize({ width, height: 800 });
      const field = page.getByLabel(label);
      await field.clear();
      await submit.click();
      await expect(field).toBeFocused();
      await expect(field).toHaveAccessibleDescription(label + " is required.");
      await field.fill(value);
    }
  } finally {
    await backend.cleanup();
  }
});

test("setup survives reload and a different household at the same origin needs setup again", async ({
  page,
}) => {
  const first = await createTestBackend({ authentication: true, fresh: true });
  const url = new URL("/settings", first.baseURL);
  try {
    await page.goto(url.href);

    await signIn(page, first);
    const currency = page.getByLabel("Base currency");
    const country = page.getByLabel("Inflation country");
    await expect(currency).toHaveValue("USD");
    await expect(country).toHaveValue("US");
    await currency.clear();
    await currency.press("Tab");
    await expect(currency).toHaveAccessibleDescription(
      "Base currency is required.",
    );
    await expect(country).toBeFocused();
    await country.clear();
    await country.press("Tab");
    await expect(country).toHaveAccessibleDescription(
      "Inflation country is required.",
    );
    await page
      .getByRole("button", { name: "Initialize household" })
      .press("Enter");
    await expect(currency).toBeFocused();
    await currency.fill("EUR");
    await country.fill("D");
    await page
      .getByRole("button", { name: "Initialize household" })
      .press("Enter");
    await expect(country).toHaveAccessibleDescription(/ISO 3166-1/);
    await expect(country).toBeFocused();
    await country.fill("DE");
    await page.getByRole("button", { name: "Initialize household" }).click();
    await expect(
      page.getByRole("heading", { name: "Household", exact: true }),
    ).toBeVisible();
    await page.reload();
    for (const [label, value] of [
      ["Base currency", "EUR"],
      ["Inflation country", "DE"],
    ] as const) {
      const term = page.getByText(label, { exact: true });
      const detail = term.locator("+ dd");
      await expect(detail).toBeVisible();
      await expect(detail).toHaveText(value);
      await expect(page.getByLabel(label)).toHaveCount(0);
    }

    await page.goto(new URL("/transactions?entry=new:exchange", url).href);
    await expect(page.getByLabel("Currency sold")).toHaveValue("EUR");
    await expect(page.getByLabel("Currency bought")).toHaveValue("USD");
    const editor = page.getByRole("dialog", { name: "Transaction editor" });
    await editor.getByRole("tab", { name: "Spend", exact: true }).click();
    await editor.getByLabel("Memo").fill("Saved EUR purchase");
    await editor.getByLabel("Memo").press("Control+s");
    await expect(editor).toHaveCount(0);
  } finally {
    await first.cleanup();
  }
  const next = await createTestBackend({ fresh: true, port: url.port });
  try {
    await page.getByRole("button", { name: "Log out" }).click();
    await page.getByLabel("Inflation country").fill("sg");
    const currency = page.getByLabel("Base currency");
    await currency.selectText();
    await currency.press("ArrowLeft");
    await currency.press("Shift+ArrowRight");
    await currency.press("Shift+ArrowRight");
    await currency.pressSequentially("sg");
    await expect(currency).toHaveValue("sgD");
    await currency.press("Enter");
    await expect(
      page.getByRole("button", { name: "SGD display mode" }),
    ).toBeVisible();
    await page.goto(new URL("/transactions?entry=new:income", url).href);
    const editor = page.getByRole("dialog", { name: "Transaction editor" });
    const income = editor.getByRole("tabpanel", { name: "Income" });
    await expect(income.getByLabel("Currency", { exact: true })).toHaveValue(
      "SGD",
    );
    await editor.getByRole("tab", { name: "Spend", exact: true }).click();
    await expect(editor.getByLabel("Memo")).toHaveValue("Saved EUR purchase");
    await expect(
      editor
        .getByRole("tabpanel", { name: "Spend" })
        .getByLabel("Currency", { exact: true }),
    ).toHaveValue("EUR");
  } finally {
    await next.cleanup();
  }
});

test("setup in an open tab discards the previous household's month totals", async ({
  page,
}) => {
  const first = await createTestBackend();
  const url = new URL("/overview", first.baseURL);
  const spend = spendTotal(page);
  try {
    await page.clock.setFixedTime(new Date("2026-05-20T12:00:00Z"));
    await page.goto(url.href);
    await expect(spend).toHaveText(/[1-9].*USD/);
  } finally {
    await first.cleanup();
  }
  const next = await createTestBackend({ fresh: true, port: url.port });
  try {
    // An outstanding Overview read can already have opened setup.
    await page
      .getByRole("link", { name: "Settings" })
      .or(page.getByLabel("Base currency"))
      .click();
    await page.getByLabel("Base currency").fill("EUR");
    await page.getByRole("button", { name: "Initialize household" }).click();
    await page.getByRole("link", { name: "Overview" }).click();
    await expect(spend).toHaveText("≈ 0.00 EUR");
  } finally {
    await next.cleanup();
  }
});

test("signing back in at the same origin loads the new household's totals", async ({
  page,
}) => {
  await page.clock.setFixedTime(new Date("2026-05-20T12:00:00Z"));
  const first = await createTestBackend({ authentication: true, fresh: true });
  const url = new URL("/overview", first.baseURL);

  const spend = spendTotal(page);
  try {
    await page.goto(url.href);
    await signIn(page, first);
    await page.getByLabel("Base currency").fill("EUR");
    await page.getByRole("button", { name: "Initialize household" }).click();
    await expect(spend).toHaveText("≈ 0.00 EUR");
    await page.getByRole("button", { name: "Log out" }).click();
    await expect(page.getByLabel("Email")).toBeVisible();
  } finally {
    await first.cleanup();
  }
  const next = await createTestBackend({
    authentication: true,
    port: url.port,
  });
  try {
    await signIn(page, next);
    await expect(spend).toHaveText(/[1-9].*USD/);
  } finally {
    await next.cleanup();
  }
});

test("logging out after authentication is disabled returns focus to the shell", async ({
  page,
}) => {
  const first = await createTestBackend({ authentication: true });
  const url = new URL("/settings", first.baseURL);
  const logout = page.getByRole("button", { name: "Log out" });
  try {
    await page.goto(url.href);
    await signIn(page, first);
    await expect(
      page.getByRole("heading", { name: "Household", exact: true }),
    ).toBeVisible();
  } finally {
    await first.cleanup();
  }
  const next = await createTestBackend({ port: url.port });
  try {
    await logout.click();
    await expect(logout).toHaveCount(0);
    await expect(
      page.getByRole("heading", { name: "Settings", exact: true }),
    ).toBeFocused();
  } finally {
    await next.cleanup();
  }
});

test("logging out into a different household replaces the previous totals and codes", async ({
  page,
}) => {
  await page.clock.setFixedTime(new Date("2026-05-20T12:00:00Z"));
  const first = await createTestBackend({ authentication: true, fresh: true });
  const url = new URL("/overview", first.baseURL);
  const spend = spendTotal(page);
  try {
    await page.goto(url.href);
    await signIn(page, first);
    await page.getByLabel("Base currency").fill("EUR");
    await page.getByRole("button", { name: "Initialize household" }).click();
    await expect(spend).toHaveText("≈ 0.00 EUR");
    await page.getByRole("link", { name: "Settings" }).click();
    await expect(
      page.getByText("Base currency", { exact: true }).locator("+ dd"),
    ).toHaveText("EUR");
  } finally {
    await first.cleanup();
  }
  const next = await createTestBackend({ port: url.port });
  try {
    await page.getByRole("button", { name: "Log out" }).click();
    await expect(
      page.getByText("Base currency", { exact: true }).locator("+ dd"),
    ).toHaveText("USD");
    await page.getByRole("link", { name: "Overview" }).click();
    await expect(spend).toHaveText(/[1-9].*USD/);
  } finally {
    await next.cleanup();
  }
});
