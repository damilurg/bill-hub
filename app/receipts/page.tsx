import { buildCabinetMetadata, renderCabinetPage } from '../cabinet-page';

export const dynamic = 'force-dynamic';

export async function generateMetadata() {
  return buildCabinetMetadata('receipts');
}

export default async function ReceiptsPage({
  searchParams,
}: {
  searchParams: Promise<{ demo?: string }>;
}) {
  return renderCabinetPage('receipts', searchParams);
}
