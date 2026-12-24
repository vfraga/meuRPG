import { expect, type Page } from '@playwright/test';

/**
 * Leaves a page that holds something unsaved by the address bar or a reload (`page.goto`, `page.reload`): the browser asks
 * its own question first (`beforeunload`), which Playwright would otherwise answer "stay". This answers "leave", and
 * checks that the question came.
 */
export async function leaveAnyway(page: Page, go: () => Promise<unknown>): Promise<void> {
  let asked = '';
  page.once('dialog', (dialog) => {
    asked = dialog.type();
    void dialog.accept();
  });
  await go();
  expect(asked).toBe('beforeunload');
}

/** Reloads a page that holds something unsaved and answers the browser's question "stay". */
export async function reloadAndStay(page: Page): Promise<void> {
  const asked = page.waitForEvent('dialog');
  // Not `page.reload()`: a reload the person refuses never ends.
  await page.evaluate(() => setTimeout(() => window.location.reload(), 0));
  const dialog = await asked;
  expect(dialog.type()).toBe('beforeunload');
  await dialog.dismiss();
}
