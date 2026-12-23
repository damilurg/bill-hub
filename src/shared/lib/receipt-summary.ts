import type { Receipt, ReceiptCategory } from './domain';

export type InternetIntegrationSummary = {
  providerId: string;
  providerName: string;
  account: string;
  plan: string;
  tariff: string;
  billingDay: number;
  liveMode?: boolean;
  lastBalance?: string;
  lastStatus?: string;
  lastSync?: string;
};

export type InternetPaymentStatus = {
  state: 'paid' | 'live_covered' | 'upcoming' | 'due_now' | 'unconfigured';
  headline: string;
  detail: string;
  nextDueDate: string;
  daysUntil: number | null;
  tariff: string;
  balance?: string;
  providerName: string;
  account: string;
  currentReceipt?: Receipt;
  lastPaidReceipt?: Receipt;
};

export type MonthlyReceiptsAnalysis = {
  /** Cards whose provider is already included inside a unified Moy Dom receipt for this period. */
  duplicateIds: Set<string>;
  /** Effective non-duplicate receipts for this period. */
  effective: Receipt[];
  /** Actionable unpaid/partial receipts that need payment now (excluding duplicates). */
  dueNow: Receipt[];
  /** Unpaid receipts scheduled for a future date (after today). */
  upcoming: Receipt[];
  /** Settled receipts for this period (excluding duplicates). */
  paid: Receipt[];
  /** Duplicate/overlapping cards kept visible with a clear "Учтено в Единой квитанции" badge. */
  duplicates: Receipt[];
  /** Factual total remaining to pay now (no double-counting duplicates). */
  factualDueNow: number;
  /** Total paid in this period (no double-counting duplicates). */
  factualPaid: number;
  /** Total billed in this period (no double-counting duplicates). */
  factualTotal: number;
  /** Smart Internet & TV status (paid, covered by balance, upcoming in future, or due now). */
  internetStatus: InternetPaymentStatus;
};

const CATEGORY_MATCH_KEYWORDS: Partial<Record<ReceiptCategory, RegExp>> = {
  heat: /(?:теплосет|отоплен|гвс|горяч\w*\s+вод)/i,
  water: /(?:водоканал|холодн\w*\s+вод|хвс|стоки)/i,
  gas: /(?:газпром|природн\w*\s+газ)/i,
  tszh: /(?:тсж|содержан\w*\s+дом|лифт|тазалык)/i,
};

function addDaysISO(isoDate: string, days: number): string {
  const [y, m, d] = isoDate.split('-').map(Number);
  if (!y || !m || !d) return '';
  const dt = new Date(Date.UTC(y, m - 1, d + days));
  return dt.toISOString().slice(0, 10);
}

function diffDaysISO(fromISO: string, toISO: string): number | null {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(fromISO) || !/^\d{4}-\d{2}-\d{2}$/.test(toISO)) return null;
  const [fy, fm, fd] = fromISO.split('-').map(Number);
  const [ty, tm, td] = toISO.split('-').map(Number);
  const ms = Date.UTC(ty, tm - 1, td) - Date.UTC(fy, fm - 1, fd);
  return Math.round(ms / 86_400_000);
}

function nextMonthPeriod(period: string): string {
  const [y, m] = period.split('-').map(Number);
  if (!y || !m) return period;
  const nm = m === 12 ? 1 : m + 1;
  const ny = m === 12 ? y + 1 : y;
  return `${ny}-${String(nm).padStart(2, '0')}`;
}

function receiptRemaining(r: Receipt): number {
  if (r.status === 'paid') return 0;
  return Math.max(0, (Number(r.amount) || 0) - (Number(r.paidAmount) || 0));
}

export function isReceiptCoveredByUnified(candidate: Receipt, unifiedReceipts: Receipt[]): boolean {
  if (unifiedReceipts.length === 0) return false;
  if (
    candidate.category === 'mydom' ||
    candidate.category === 'electricity' ||
    candidate.category === 'internet'
  ) {
    return false;
  }
  const re = CATEGORY_MATCH_KEYWORDS[candidate.category];
  if (!re) return false;
  return unifiedReceipts.some((u) => {
    if (u.id === candidate.id) return false;
    return (u.items || []).some((it) => re.test(it.name));
  });
}

export function computeInternetStatus(
  allReceipts: Receipt[],
  monthlyReceipts: Receipt[],
  internet: InternetIntegrationSummary | null | undefined,
  period: string,
  todayISO: string,
): InternetPaymentStatus {
  const providerName = internet?.providerName || 'Homeline (Хоумлайн)';
  const account = internet?.account || '';
  const tariff = internet?.tariff || '0.00';
  const tariffNum = Number(tariff) || 0;
  const billingDay = Math.min(28, Math.max(1, Number(internet?.billingDay) || 1));
  const dayStr = String(billingDay).padStart(2, '0');

  const currentReceipt = monthlyReceipts.find((r) => r.category === 'internet');
  const paidInternetHistory = allReceipts
    .filter((r) => r.category === 'internet' && r.status === 'paid')
    .sort((a, b) => (b.paidDate || b.period).localeCompare(a.paidDate || a.period));
  const lastPaid = paidInternetHistory[0];

  const liveBalanceStr = internet?.lastBalance;
  const liveBalanceNum = liveBalanceStr ? Number(String(liveBalanceStr).replace(',', '.')) : NaN;

  // 1. Already paid in this period
  if (currentReceipt && currentReceipt.status === 'paid') {
    const nextDate = `${nextMonthPeriod(period)}-${dayStr}`;
    const days = diffDaysISO(todayISO, nextDate);
    return {
      state: 'paid',
      headline: `Оплачено за этот месяц (${currentReceipt.paidAmount || currentReceipt.amount} сом)`,
      detail: currentReceipt.paidDate
        ? `Оплачено ${currentReceipt.paidDate}. Следующий платёж ориентировочно ${nextDate}.`
        : `Следующий платёж ориентировочно ${nextDate}.`,
      nextDueDate: nextDate,
      daysUntil: days,
      tariff: currentReceipt.amount || tariff,
      balance: liveBalanceStr,
      providerName,
      account: currentReceipt.account || account,
      currentReceipt,
      lastPaidReceipt: lastPaid,
    };
  }

  // 2. Unpaid receipt exists in this period: distinguish due now vs upcoming future date
  if (currentReceipt) {
    const due = currentReceipt.dueDate || `${period}-${dayStr}`;
    const days = diffDaysISO(todayISO, due);
    const isFuture = days !== null && days > 0;
    return {
      state: isFuture ? 'upcoming' : 'due_now',
      headline: isFuture
        ? `Предстоит оплатить в будущем — до ${due}`
        : `Требует оплаты (${receiptRemaining(currentReceipt).toFixed(2)} сом)`,
      detail: isFuture
        ? `До списания осталось ${days} дн. · тариф ${currentReceipt.amount} сом.`
        : `Срок оплаты ${due} · сумма ${receiptRemaining(currentReceipt).toFixed(2)} сом.`,
      nextDueDate: due,
      daysUntil: days,
      tariff: currentReceipt.amount || tariff,
      balance: liveBalanceStr,
      providerName,
      account: currentReceipt.account || account,
      currentReceipt,
      lastPaidReceipt: lastPaid,
    };
  }

  // 3. No receipt for this period yet — check live Homeline balance first
  if (Number.isFinite(liveBalanceNum) && tariffNum > 0 && liveBalanceNum >= tariffNum) {
    const nextDate = `${nextMonthPeriod(period)}-${dayStr}`;
    const days = diffDaysISO(todayISO, nextDate);
    return {
      state: 'live_covered',
      headline: `На балансе ${liveBalanceNum.toFixed(2)} сом — хватает на оплату`,
      detail: `Баланс в ${providerName} покрывает тариф ${tariffNum.toFixed(2)} сом. Автосписание ${nextDate}.`,
      nextDueDate: nextDate,
      daysUntil: days,
      tariff,
      balance: liveBalanceStr,
      providerName,
      account,
      lastPaidReceipt: lastPaid,
    };
  }

  // 4. Infer cycle from last paid internet receipt (+30 days from paidDate)
  if (lastPaid && lastPaid.paidDate && /^\d{4}-\d{2}-\d{2}$/.test(lastPaid.paidDate)) {
    const estNext = addDaysISO(lastPaid.paidDate, 30);
    const days = diffDaysISO(todayISO, estNext);
    if (days !== null && days > 0) {
      return {
        state: 'upcoming',
        headline: `Оплачено ${lastPaid.paidDate} · следующая оплата ${estNext}`,
        detail: `Ещё не просрочено (через ${days} дн.) · абонплата ${tariffNum > 0 ? tariffNum.toFixed(2) : lastPaid.amount} сом.`,
        nextDueDate: estNext,
        daysUntil: days,
        tariff: tariffNum > 0 ? tariff : lastPaid.amount,
        balance: liveBalanceStr,
        providerName,
        account: account || lastPaid.account,
        lastPaidReceipt: lastPaid,
      };
    }
    return {
      state: 'due_now',
      headline: `Пора продлить интернет (${tariffNum > 0 ? tariffNum.toFixed(2) : lastPaid.amount} сом)`,
      detail: `Прошлая оплата была ${lastPaid.paidDate} (30-дневный цикл истёк ${estNext}).`,
      nextDueDate: estNext,
      daysUntil: days,
      tariff: tariffNum > 0 ? tariff : lastPaid.amount,
      balance: liveBalanceStr,
      providerName,
      account: account || lastPaid.account,
      lastPaidReceipt: lastPaid,
    };
  }

  // 5. Configured in PostgreSQL, no payment history yet
  if (account || tariffNum > 0) {
    const periodDue = `${period}-${dayStr}`;
    const days = diffDaysISO(todayISO, periodDue);
    const isFuture = days !== null && days > 0;
    return {
      state: isFuture ? 'upcoming' : 'due_now',
      headline: isFuture
        ? `Запланировано на ${periodDue} (${tariffNum.toFixed(2)} сом)`
        : `Счёт за ${period} ещё не отмечен (${tariffNum.toFixed(2)} сом)`,
      detail: account
        ? `Договор ${providerName} · Л/с ${account} · день списания: ${billingDay}-е число.`
        : `Договор ${providerName} · день списания: ${billingDay}-е число.`,
      nextDueDate: periodDue,
      daysUntil: days,
      tariff,
      balance: liveBalanceStr,
      providerName,
      account,
    };
  }

  return {
    state: 'unconfigured',
    headline: 'Интернет-провайдер не настроен',
    detail:
      'Добавьте договор (Homeline, Aknet и др.), чтобы видеть статус оплаты и дату следующего списания.',
    nextDueDate: '',
    daysUntil: null,
    tariff: '0.00',
    providerName,
    account: '',
  };
}

export function analyzeMonthlyReceipts(
  monthlyReceipts: Receipt[],
  allReceipts: Receipt[],
  internet: InternetIntegrationSummary | null | undefined,
  period: string,
  todayISO: string,
): MonthlyReceiptsAnalysis {
  const duplicateIds = new Set<string>();
  const unifiedReceipts = monthlyReceipts.filter((r) => r.category === 'mydom');

  // 1. Detect same-category duplicate cards in the same period (e.g. two 'mydom' or two 'electricity' cards).
  // Keep the most informative card (paid > has PDF > higher amount > newer), flag extras as duplicates.
  const byCat = new Map<string, Receipt[]>();
  for (const r of monthlyReceipts) {
    if (r.category === 'other') continue;
    const arr = byCat.get(r.category) || [];
    arr.push(r);
    byCat.set(r.category, arr);
  }
  for (const group of byCat.values()) {
    if (group.length <= 1) continue;
    const ranked = [...group].sort((a, b) => {
      const score = (x: Receipt) =>
        (x.status === 'paid' ? 100 : 0) +
        (x.fileData?.startsWith('data:application/pdf') ? 40 : 0) +
        (x.account ? 20 : 0) +
        ((Number(x.amount) || 0) > 0 ? 10 : 0);
      return score(b) - score(a);
    });
    for (let i = 1; i < ranked.length; i++) {
      duplicateIds.add(ranked[i].id);
    }
  }

  // 2. Detect standalone municipal cards already covered inside a unified Moy Dom receipt (e.g. standalone 'heat' + 'mydom' containing Бишкектеплосеть).
  for (const r of monthlyReceipts) {
    if (!duplicateIds.has(r.id) && isReceiptCoveredByUnified(r, unifiedReceipts)) {
      duplicateIds.add(r.id);
    }
  }

  const effective: Receipt[] = [];
  const duplicates: Receipt[] = [];
  const dueNow: Receipt[] = [];
  const upcoming: Receipt[] = [];
  const paid: Receipt[] = [];

  for (const r of monthlyReceipts) {
    if (duplicateIds.has(r.id)) {
      duplicates.push(r);
      continue;
    }
    effective.push(r);
    if (r.status === 'paid') {
      paid.push(r);
    } else if (r.category === 'internet' && r.dueDate && r.dueDate > todayISO) {
      upcoming.push(r);
    } else {
      dueNow.push(r);
    }
  }

  const factualTotal = effective.reduce((s, r) => s + (Number(r.amount) || 0), 0);
  const factualPaid = effective.reduce((s, r) => s + (Number(r.paidAmount) || 0), 0);
  const factualDueNow = dueNow.reduce((s, r) => s + receiptRemaining(r), 0);

  const internetStatus = computeInternetStatus(allReceipts, effective, internet, period, todayISO);

  return {
    duplicateIds,
    effective,
    dueNow,
    upcoming,
    paid,
    duplicates,
    factualDueNow,
    factualPaid,
    factualTotal,
    internetStatus,
  };
}

const RU_SHORT_MONTHS = [
  'Янв',
  'Фев',
  'Мар',
  'Апр',
  'Май',
  'Июн',
  'Июл',
  'Авг',
  'Сен',
  'Окт',
  'Ноя',
  'Дек',
];

export function formatSom(value: string | number): string {
  const num = typeof value === 'number' ? value : Number(String(value).replace(',', '.'));
  if (!Number.isFinite(num)) return String(value);
  return num.toLocaleString('ru-RU', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

export function formatFeedDate(isoDate: string): string {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(isoDate)) return isoDate;
  const [y, m, d] = isoDate.split('-').map(Number);
  const mon = RU_SHORT_MONTHS[(m || 1) - 1] || '';
  return `${String(d).padStart(2, '0')} ${mon} ${y}`;
}

export type ReceiptFeedEntry = {
  id: string;
  dateISO: string;
  providerTitle: string;
  subtitle: string;
  amount: string;
  tone: 'due' | 'upcoming' | 'paid';
  badgeHint: string;
  receipt: Receipt;
};

export type ReceiptFeedDayGroup = {
  dateISO: string;
  dateLabel: string;
  entries: ReceiptFeedEntry[];
};

function shortProviderName(r: Receipt): string {
  if (r.category === 'electricity') return 'БиПЭС · ОАО «НЭСК»';
  if (r.category === 'internet') return r.title.replace(/^Интернет\s*·\s*/i, '') || 'HomeLine';
  if (r.category === 'heat') return 'БишкекТеплосеть';
  if (r.category === 'water') return 'БишкекВодоКанал';
  if (r.category === 'gas') return 'Газпром Кыргызстан';
  if (r.category === 'mydom') return 'Единая квитанция · Мой дом';
  if (r.category === 'tszh') return 'ТСЖ / МП Тазалык';
  return r.title;
}

function feedSubtitle(r: Receipt, tone: 'due' | 'upcoming' | 'paid'): string {
  if (tone === 'paid') {
    const via = r.paymentMethod ? ` через ${r.paymentMethod}` : '';
    return `Счёт оплачен${via}`;
  }
  const kindLabel =
    r.category === 'electricity'
      ? 'Электричество'
      : r.category === 'internet'
        ? 'Интернет'
        : r.category === 'heat'
          ? 'Отопление'
          : r.category === 'water'
            ? 'Водоснабжение'
            : r.category === 'gas'
              ? 'Природный газ'
              : r.category === 'mydom'
                ? 'Единую квитанцию'
                : 'ЖКХ';
  if (r.dueDate) {
    const [y, m, d] = r.dueDate.split('-');
    const dueRu = y && m && d ? `${d}.${m}.${y}` : r.dueDate;
    return tone === 'upcoming'
      ? `Предстоит оплатить до ${dueRu} за ${kindLabel}`
      : `Новый счёт за ${kindLabel} · до ${dueRu}`;
  }
  return `Новый счёт за ${kindLabel}`;
}

export function buildReceiptFeed(
  receipts: Receipt[],
  todayISO: string,
  limit = 12,
): ReceiptFeedDayGroup[] {
  const entries: ReceiptFeedEntry[] = receipts.map((r) => {
    const isPaid = r.status === 'paid';
    const isUpcoming =
      !isPaid && r.category === 'internet' && Boolean(r.dueDate && r.dueDate > todayISO);
    const tone: 'due' | 'upcoming' | 'paid' = isPaid ? 'paid' : isUpcoming ? 'upcoming' : 'due';
    const rawDate =
      (isPaid ? r.paidDate : '') ||
      (r.created ? r.created.slice(0, 10) : '') ||
      r.dueDate ||
      `${r.period}-01`;
    const dateISO = /^\d{4}-\d{2}-\d{2}$/.test(rawDate) ? rawDate : `${r.period}-01`;
    const remaining = Math.max(0, (Number(r.amount) || 0) - (Number(r.paidAmount) || 0));
    const displayAmount = isPaid
      ? r.paidAmount || r.amount
      : r.status === 'partial'
        ? remaining.toFixed(2)
        : r.amount;
    return {
      id: r.id,
      dateISO,
      providerTitle: shortProviderName(r),
      subtitle: feedSubtitle(r, tone),
      amount: displayAmount,
      tone,
      badgeHint: r.category === 'other' ? r.title : r.category,
      receipt: r,
    };
  });

  entries.sort((a, b) => {
    const cmp = b.dateISO.localeCompare(a.dateISO);
    if (cmp !== 0) return cmp;
    if (a.tone !== b.tone) {
      const rank = { due: 0, upcoming: 1, paid: 2 };
      return rank[a.tone] - rank[b.tone];
    }
    return a.providerTitle.localeCompare(b.providerTitle, 'ru');
  });

  const groups: ReceiptFeedDayGroup[] = [];
  for (const entry of entries.slice(0, limit)) {
    const last = groups[groups.length - 1];
    if (last && last.dateISO === entry.dateISO) {
      last.entries.push(entry);
    } else {
      groups.push({
        dateISO: entry.dateISO,
        dateLabel: formatFeedDate(entry.dateISO),
        entries: [entry],
      });
    }
  }
  return groups;
}
