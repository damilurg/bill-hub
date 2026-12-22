import type { Metadata } from 'next';
import { getServerI18n } from './i18n';
import './globals.css';

export async function generateMetadata(): Promise<Metadata> {
  const { messages } = await getServerI18n();
  return {
    title: messages.meta.title,
    description: messages.meta.description,
    icons: {
      icon: '/favicon.svg',
      shortcut: '/favicon.svg',
    },
  };
}

export default async function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  const { locale, messages } = await getServerI18n();
  return (
    <html lang={locale}>
      <body className="antialiased">
        <a href="#main-content" className="skip_link">
          {messages.a11y.skipToContent}
        </a>
        {children}
      </body>
    </html>
  );
}
