import { chromium } from "playwright";
import assert from "node:assert/strict";
const [url, code] = process.argv.slice(2);
const browser = await chromium.launch({ channel: "chrome", headless: true });
try {
  const page = await browser.newPage({
    viewport: { width: 1440, height: 880 },
  });
  page.setDefaultTimeout(5000);
  await page.goto(url);
  await page.getByPlaceholder("搜索名称、标识、地址或标签").fill(code);
  await page
    .locator("tbody tr")
    .filter({ hasText: code })
    .getByText("1 / 2")
    .click();
  const dialog = page.getByRole("dialog");
  await dialog.getByText("abc123").waitFor();
  assert.equal(await dialog.getByText("orders", { exact: true }).count(), 2);
  await dialog.locator(".find input").first().fill("sales");
  await dialog.getByText("Degraded").waitFor({ state: "hidden" });
  await dialog.getByRole("tab", { name: /集群/ }).click();
  await dialog.getByText("v1.31").waitFor();
  await dialog.getByText("2 个应用").click();
  await dialog.getByText("abc123").waitFor();
  await dialog.getByRole("button", { name: "立即采集" }).click();
  await page.getByText("资源已更新").waitFor();
} finally {
  await browser.close();
}
