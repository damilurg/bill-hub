import { buildCabinetMetadata, renderCabinetPage } from '../cabinet-page';

export const dynamic = 'force-dynamic';

export async function generateMetadata() {
  return buildCabinetMetadata('connections');
}

export default async function ConnectionsPage({
  searchParams,
}: {
  searchParams: Promise<{ demo?: string }>;
}) {
  return renderCabinetPage('connections', searchParams);
}
