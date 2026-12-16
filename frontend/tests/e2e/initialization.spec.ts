import { expect, test } from "@playwright/test";
import { createTestBackend } from "@tests/e2e/backend-lifecycle";

test("setup survives reload and a different household at the same origin needs setup again", async ({
  page,
}) => {
  const first = await createTestBackend({ authentication: true, fresh: true });
  const url = new URL("/settings", first.baseURL);
  try {
    await page.goto(url.href);

    await page.getByLabel("Email").fill(first.authentication!.email);
    await page.getByLabel("Password").fill(first.authentication!.password);
    await page.getByRole("button", { name: "Enter Mina" }).click();
    const currency = page.getByLabel("Base currency");
    const country = page.getByLabel("Inflation country");
    await expect(currency).toHaveValue("USD");
    await expect(country).toHaveValue("US");
    await currency.fill("EUR");
    await country.fill("DE");
    await page.getByRole("button", { name: "Initialize household" }).click();
    await expect(
      page.getByRole("heading", { name: "Household", exact: true }),
    ).toBeVisible();
    await page.reload();
    await expect(page.getByText("EUR", { exact: true })).toBeVisible();
    await expect(page.getByText("DE", { exact: true })).toBeVisible();
    await expect(page.getByLabel("Base currency")).toHaveCount(0);
  } finally {
    await first.cleanup();
  }
  const next = await createTestBackend({ fresh: true, port: url.port });
  try {
    await page.goto(new URL("/transactions", url).href);
    await page.getByLabel("Base currency").fill("GBP");
    await page.getByLabel("Inflation country").fill("GB");
    await page.getByRole("button", { name: "Initialize household" }).click();
    await expect(
      page.getByRole("button", { name: "GBP display mode" }),
    ).toBeVisible();
  } finally {
    await next.cleanup();
  }
});
