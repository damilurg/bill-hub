import { buildCabinetMetadata, renderCabinetPage } from '../cabinet-page';

export const dynamic = 'force-dynamic';

export async function generateMetadata() {
  return buildCabinetMetadata('profile');
}

export default async function ProfilePage({
  searchParams,
}: {
  searchParams: Promise<{ demo?: string }>;
}) {
  return renderCabinetPage('profile', searchParams);
}
