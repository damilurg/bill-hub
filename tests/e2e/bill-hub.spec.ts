import { expect, test } from '@playwright/test';

const E2E_PASSWORD = process.env.E2E_PASSWORD || 'e2e-disposable-test-password-123';

test.describe('Bill Hub E2E', () => {
  test('unauthenticated demo mode loads foo/bar data and navigates all sections', async ({
    page,
  }) => {
    await page.goto('/');
    await expect(page.getByText('Войдите, чтобы сохранять показания')).toBeVisible();

    await page.getByRole('button', { name: 'Посмотреть пример' }).first().click();
    await expect(page.getByText(/Режим примера · вымышленные данные/)).toBeVisible();

    // Previous confirmed readings from last month are shown on dials
    await expect(page.getByText('было: 128 м³')).toBeVisible();
    await expect(page.getByText('было: 420 м³')).toBeVisible();

    // Receipts tab
    await page.getByRole('button', { name: /Квитанции/ }).click();
    await expect(page.getByText('Единая квитанция · Мэрия г. Бишкек')).toBeVisible();

    // Connections tab
    await page.getByRole('button', { name: /Подключения/ }).click();
    await expect(page.getByRole('heading', { name: 'Бишкекводоканал' })).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Мой дом (mydom.kg)' })).toBeVisible();

    // History tab
    await page.getByRole('button', { name: /История/ }).click();
    await expect(page.getByText('Журнал показаний')).toBeVisible();

    // Exit demo
    await page.getByRole('button', { name: 'Выйти из примера' }).first().click();
    await expect(page.getByText('Войдите, чтобы сохранять показания')).toBeVisible();
  });

  test('login, account & reading CRUD, receipt payment, persistence, and logout', async ({
    page,
  }) => {
    await page.goto('/login');

    // Wrong password rejected
    await page.fill('input[name="password"]', 'wrong-password');
    await page.getByRole('button', { name: 'Войти' }).click();
    await expect(page.getByRole('alert')).toBeVisible();

    // Valid login succeeds
    await page.fill('input[name="password"]', E2E_PASSWORD);
    await page.getByRole('button', { name: 'Войти' }).click();
    await page.waitForURL('/');
    await expect(page.getByRole('button', { name: 'Выйти' })).toBeVisible();

    // Add Gas account via meter card
    const gasCard = page.locator('article.meter_card.gas');
    await gasCard.getByRole('button', { name: /Добавить/ }).click();
    const dialog = page.locator('dialog[open]');
    await dialog.locator('#account_number').fill('000000001');
    await dialog.locator('input[id^="previous_"]').fill('410');
    await dialog.getByRole('button', { name: /Сохранить счёт/ }).click();
    await expect(dialog).toBeHidden();
    await expect(gasCard.getByText('••••0001', { exact: true })).toBeVisible();

    // Enter Gas reading & check live delta calculation + save draft
    await gasCard.locator('input.meter_hidden_input').fill('425');
    await expect(gasCard.getByText('Расход: +15 м³')).toBeVisible();
    await gasCard.getByRole('button', { name: /Сохранить/ }).click();
    await expect(gasCard.locator('.status_pill')).toHaveText('Черновик');

    // Add Receipt & mark it paid
    await page.getByRole('button', { name: /Квитанции/ }).click();
    await page
      .getByRole('button', { name: /Добавить квитанцию/ })
      .first()
      .click();
    const recDialog = page.locator('dialog[open]');
    await recDialog.locator('#receipt_title').fill('Foo Квитанция E2E');
    await recDialog.locator('#receipt_account').fill('0000001');
    await recDialog.locator('#receipt_amount').fill('550.00');
    await recDialog.getByRole('button', { name: /Сохранить квитанцию/ }).click();
    await expect(recDialog).toBeHidden();

    const receiptCard = page.locator('article.receipt_card', { hasText: 'Foo Квитанция E2E' });
    await expect(receiptCard).toBeVisible();
    await receiptCard.getByRole('button', { name: /Отметить оплату/ }).click();

    const payDialog = page.locator('dialog[open]');
    await payDialog.locator('input[type="checkbox"]').check();
    await payDialog.getByRole('button', { name: /Подтвердить оплату/ }).click();
    await expect(payDialog).toBeHidden();
    await expect(receiptCard.getByText('✓ Оплачено')).toBeVisible();

    // Reload browser and confirm PostgreSQL persistence
    await page.reload();
    await expect(page.locator('article.meter_card.gas .status_pill')).toHaveText('Черновик');
    await page.getByRole('button', { name: /Квитанции/ }).click();
    await expect(
      page
        .locator('article.receipt_card', { hasText: 'Foo Квитанция E2E' })
        .getByText('✓ Оплачено'),
    ).toBeVisible();

    // Logout
    await page.getByRole('button', { name: 'Выйти' }).click();
    await page.waitForURL('/login');
  });

  test('server-side i18n switching (RU <-> EN) and WCAG 2.2 AA landmarks/keyboard a11y', async ({
    page,
  }) => {
    await page.goto('/');

    // Default Russian SSR lang attribute & skip link
    await expect(page.locator('html')).toHaveAttribute('lang', 'ru');
    const skipLink = page.locator('a.skip_link');
    await expect(skipLink).toHaveAttribute('href', '#main-content');
    await expect(page.locator('main#main-content')).toBeVisible();
    await expect(page.locator('aside[aria-label]')).toBeVisible();
    await expect(page.locator('nav[aria-label]')).toHaveCount(2);

    // Switch language via Next.js Server Action -> SSR updates <html lang="en"> & UI copy
    await page.getByRole('button', { name: 'EN', exact: true }).click();
    await expect(page.locator('html')).toHaveAttribute('lang', 'en');
    await expect(page.getByRole('heading', { name: /Readings\./ })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Open demo' }).first()).toBeVisible();

    // Reload keeps EN from server cookie
    await page.reload();
    await expect(page.locator('html')).toHaveAttribute('lang', 'en');
    await expect(page.getByRole('heading', { name: /Readings\./ })).toBeVisible();

    // Switch back to RU
    await page.getByRole('button', { name: 'RU', exact: true }).click();
    await expect(page.locator('html')).toHaveAttribute('lang', 'ru');
    await expect(page.getByRole('heading', { name: /Показания\./ })).toBeVisible();
  });
});
