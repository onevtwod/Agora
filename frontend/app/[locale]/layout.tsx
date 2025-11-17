import type { Metadata } from "next";
import { Geist, Geist_Mono, Inter } from "next/font/google";
import { NextIntlClientProvider } from 'next-intl';
import { getMessages } from 'next-intl/server';
import { notFound } from 'next/navigation';
import { locales } from '@/i18n/config';
import { AuthProvider } from "@/contexts/AuthContext";
import { ThemeProvider } from "@/contexts/ThemeContext";
import { CartProvider } from "@/contexts/CartContext";
import { ToastProvider } from "@/contexts/ToastContext";
import GoogleOAuthProvider from "@/components/GoogleOAuthProvider";
import ErrorBoundary from "@/components/ErrorBoundary";
import Header from "@/components/Header";
import Footer from "@/components/Footer";
import "../globals.css";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

const inter = Inter({
  variable: "--font-inter",
  subsets: ["latin"],
  display: "swap",
});

export const metadata: Metadata = {
  title: "Agora - Decentralized E-Commerce Platform",
  description: "Shop with cryptocurrency. Fast, secure, decentralized e-commerce.",
  viewport: {
    width: 'device-width',
    initialScale: 1,
    maximumScale: 5,
  },
  icons: {
    icon: '/agora-high-resolution-logo-only.png',
    shortcut: '/agora-high-resolution-logo-only.png',
    apple: '/agora-high-resolution-logo-only.png',
  },
};

export function generateStaticParams() {
  return locales.map((locale) => ({ locale }));
}

export default async function LocaleLayout({
  children,
  params,
}: Readonly<{
  children: React.ReactNode;
  params: Promise<{ locale: string }>;
}>) {
  const { locale } = await params;

  // Ensure that the incoming `locale` is valid
  if (!locales.includes(locale as any)) {
    notFound();
  }

  // Providing all messages to the client
  // side is the easiest way to get started
  const messages = await getMessages();

  return (
    <html lang={locale} suppressHydrationWarning>
      <body
        className={`${geistSans.variable} ${geistMono.variable} ${inter.variable} antialiased flex flex-col min-h-screen`}
      >
        <ErrorBoundary>
        <NextIntlClientProvider messages={messages}>
          <GoogleOAuthProvider>
            <ThemeProvider>
              <ToastProvider>
                <AuthProvider>
                  <CartProvider>
                    <Header />
                    <main className="flex-1">{children}</main>
                    <Footer />
                  </CartProvider>
                </AuthProvider>
              </ToastProvider>
            </ThemeProvider>
          </GoogleOAuthProvider>
        </NextIntlClientProvider>
        </ErrorBoundary>
      </body>
    </html>
  );
}
