import { buildCabinetMetadata, renderCabinetPage } from './cabinet-page';

export const dynamic = 'force-dynamic';

export async function generateMetadata() {
  return buildCabinetMetadata('readings');
}

export default async function ReadingsPage({
  searchParams,
}: {
  searchParams: Promise<{ demo?: string }>;
}) {
  return renderCabinetPage('readings', searchParams);
}
