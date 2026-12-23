import { buildCabinetMetadata, renderCabinetPage } from '../cabinet-page';

export const dynamic = 'force-dynamic';

export async function generateMetadata() {
  return buildCabinetMetadata('history');
}

export default async function HistoryPage({
  searchParams,
}: {
  searchParams: Promise<{ demo?: string }>;
}) {
  return renderCabinetPage('history', searchParams);
}
