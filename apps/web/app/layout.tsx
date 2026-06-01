import type { Metadata } from 'next';
import './globals.css';

export const metadata: Metadata = {
  title: 'Automotive Service SaaS',
  description: 'Phase 0 environment scaffold',
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
